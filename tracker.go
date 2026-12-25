package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

var errStorage = errors.New("无法读写本地数据库，请检查磁盘空间和目录权限")

type Settings struct {
	RememberIcons bool              `json:"rememberIcons"`
	Sky           string            `json:"sky"`
	Quiet         bool              `json:"quiet"`
	Language      string            `json:"language"`
	IdleMinutes   int               `json:"idleMinutes"`
	Hourly        float64           `json:"hourly"`
	Leave         string            `json:"leave"`
	Categories    map[string]string `json:"categories"`
}

type Usage struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	Seconds  int    `json:"seconds"`
}

type Snapshot struct {
	IconVersion uint64   `json:"iconVersion"`
	Lifetime    *Totals  `json:"lifetime,omitempty"`
	Today       *Totals  `json:"today,omitempty"`
	Tray        bool     `json:"tray"`
	Settings    Settings `json:"settings"`
	Rows        []Usage  `json:"rows"`
	State       string   `json:"state"`
	Current     Usage    `json:"current"`
	Running     bool     `json:"running"`
	Warning     bool     `json:"warning"`
}

type Totals struct {
	Focus int `json:"focus"`
	Break int `json:"break"`
	Other int `json:"other"`
}

func (s *Totals) add(category string, seconds int) {
	switch category {
	case "focus":
		s.Focus += seconds
	case "break":
		s.Break += seconds
	case "other":
		s.Other += seconds
	}
}

type key struct{ day, name string }

type islandCache struct {
	day        string
	all, today Totals
}

func (c *islandCache) add(day, category string, seconds int) {
	c.all.add(category, seconds)
	if day == c.day {
		c.today.add(category, seconds)
	}
}

type tracker struct {
	icons          map[string]string
	iconVersion    uint64
	lastIconMiss   string
	retryIconAt    time.Time
	db             *sql.DB
	settings       Settings
	running        bool
	state, current string
	streak         int
	last           time.Time
	pending        map[key]int
	unsaved        int
	writeErr       error
	island         *islandCache
}

func openTracker(path string) (*tracker, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`PRAGMA busy_timeout=2500;
		CREATE TABLE IF NOT EXISTS usage(day TEXT NOT NULL, name TEXT NOT NULL, seconds INTEGER NOT NULL,
			PRIMARY KEY(day,name));
		CREATE TABLE IF NOT EXISTS preferences(id INTEGER PRIMARY KEY CHECK(id=1), value TEXT NOT NULL);
		CREATE TABLE IF NOT EXISTS app_icons(name TEXT PRIMARY KEY, image TEXT NOT NULL);`)
	if err != nil {
		db.Close()
		return nil, err
	}
	t := &tracker{db: db, state: "paused", pending: map[key]int{}, icons: map[string]string{},
		settings: Settings{Sky: "auto", Language: "zh", IdleMinutes: 5, Leave: "18:00", Categories: map[string]string{}}}
	var raw string
	err = db.QueryRow("SELECT value FROM preferences WHERE id=1").Scan(&raw)
	if err == nil {
		err = json.Unmarshal([]byte(raw), &t.settings)
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		db.Close()
		return nil, err
	}
	if t.settings.RememberIcons {
		t.loadIcons()
	}
	return t, nil
}

func (s Settings) category(name string) string {
	if cat, ok := s.Categories[name]; ok {
		return cat
	}
	switch name {
	case "code", "codex", "antigravity", "chatgpt", "idea64", "devenv", "cursor", "pycharm64", "webstorm64", "postman", "windowsterminal", "excel", "winword", "powerpnt", "wsl", "goland64", "datagrip64", "figma", "notepad++", "obsidian", "wps":
		return "focus"
	case "bilibili", "douyin", "steam", "steamwebhelper", "iqiyi", "wegame", "youku":
		return "break"
	}
	return "other"
}

func (t *tracker) save(s Settings) error {
	switch s.Sky {
	case "auto", "dawn", "day", "dusk", "night":
	default:
		return errors.New("无效的岛屿场景")
	}
	if s.Language != "zh" && s.Language != "en" {
		return errors.New("无效的语言设置")
	}
	_, err := time.Parse("15:04", s.Leave)
	if err != nil || len(s.Leave) != 5 || s.IdleMinutes < 1 || s.IdleMinutes > 60 || s.Hourly < 0 || s.Hourly > 100000 || s.Categories == nil {
		return errors.New("请检查空闲时间、时薪或下班时间")
	}
	for k, v := range s.Categories {
		if k == "" || len(k) > 1024 || strings.ContainsAny(k, `\/:`) || (v != "focus" && v != "break" && v != "other" && v != "ignore") {
			return errors.New("无效的应用分类")
		}
	}
	raw, err := json.Marshal(s)
	if err != nil {
		return err
	}
	tx, err := t.db.Begin()
	if err != nil {
		return errStorage
	}
	defer tx.Rollback()
	if _, err = tx.Exec("INSERT OR REPLACE INTO preferences VALUES(1,?)", string(raw)); err != nil {
		return errStorage
	}
	if err = t.saveIconPreferences(tx, s); err != nil || tx.Commit() != nil {
		return errStorage
	}
	for name := range t.icons {
		if s.category(name) == "ignore" {
			delete(t.icons, name)
			t.iconVersion++
		}
	}
	t.settings = s
	t.island = nil
	if s.category(t.current) == "ignore" {
		t.current = ""
		t.state = "ignored"
		t.streak = 0
	}
	return nil
}

func (t *tracker) setRunning(on bool, now time.Time) error {
	t.current = ""
	t.streak = 0
	t.last = now
	t.running = on
	if on {
		t.state = "waiting"
		return nil
	}
	t.state = "paused"
	t.writeErr = t.flush()
	return t.writeErr
}

// Each tick represents at most one observed second, never the elapsed sleep interval.
func (t *tracker) tick(now time.Time, name, state string) {
	if !t.running {
		return
	}
	gap := now.Sub(t.last)
	t.last = now
	if name != "" && t.settings.category(name) == "ignore" {
		name = ""
		state = "ignored"
	}
	if name != t.current || gap > 2*time.Second {
		t.streak = 0
	}
	t.current = name
	t.state = state
	if name == "" || gap > 2*time.Second || gap < 500*time.Millisecond {
		return
	}
	day := now.Format(time.DateOnly)
	t.pending[key{day, name}]++
	if t.island != nil {
		t.island.add(day, t.settings.category(name), 1)
	}
	t.unsaved++
	t.streak++
}

func (t *tracker) flush() error {
	if t.unsaved == 0 {
		return nil
	}
	tx, err := t.db.Begin()
	if err != nil {
		return errStorage
	}
	defer tx.Rollback()
	for k, n := range t.pending {
		_, err = tx.Exec(`INSERT INTO usage VALUES(?,?,?) ON CONFLICT(day,name)
			DO UPDATE SET seconds=seconds+excluded.seconds`, k.day, k.name, n)
		if err != nil {
			return errStorage
		}
	}
	if err = tx.Commit(); err != nil {
		return errStorage
	}
	clear(t.pending)
	t.unsaved = 0
	return nil
}

func dateRange(now time.Time, period string) (string, string, error) {
	start := now
	switch period {
	case "day":
	case "week":
		start = now.AddDate(0, 0, -(int(now.Weekday())+6)%7)
	case "month":
		start = now.AddDate(0, 0, 1-now.Day())
	default:
		return "", "", fmt.Errorf("无效周期: %s", period)
	}
	return start.Format(time.DateOnly), now.Format(time.DateOnly), nil
}

// Rebuild on a date or classification change. Pending seconds are counted
// when observed, never when flushed. Return a copy before releasing App.mu.
func (t *tracker) islandTotals(day string) (islandCache, error) {
	if t.island == nil || t.island.day != day {
		rows, err := t.db.Query(`SELECT name,SUM(seconds),SUM(CASE WHEN day=? THEN seconds ELSE 0 END)
			FROM usage GROUP BY name`, day)
		if err != nil {
			return islandCache{}, errStorage
		}
		defer rows.Close()
		sum := islandCache{day: day}
		for rows.Next() {
			var name string
			var seconds, today int
			if rows.Scan(&name, &seconds, &today) != nil {
				return islandCache{}, errStorage
			}
			category := t.settings.category(name)
			sum.all.add(category, seconds)
			sum.today.add(category, today)
		}
		if rows.Err() != nil {
			return islandCache{}, errStorage
		}
		for k, n := range t.pending {
			sum.add(k.day, t.settings.category(k.name), n)
		}
		t.island = &sum
	}
	return *t.island, nil
}

func (t *tracker) snapshot(now time.Time, period string) (Snapshot, error) {
	result := Snapshot{IconVersion: t.iconVersion, Settings: t.settings, Running: t.running, State: t.state, Warning: t.writeErr != nil,
		Current: Usage{t.current, t.settings.category(t.current), t.streak}, Rows: []Usage{}}
	if period == "live" {
		return result, nil
	}
	if period == "island" {
		totals, err := t.islandTotals(now.Format(time.DateOnly))
		if err != nil {
			return result, err
		}
		result.Lifetime = &totals.all
		result.Today = &totals.today
		return result, nil
	}
	from, to, err := dateRange(now, period)
	if err != nil {
		return result, err
	}
	rows, err := t.db.Query("SELECT name,SUM(seconds) FROM usage WHERE day BETWEEN ? AND ? GROUP BY name", from, to)
	if err != nil {
		return result, errStorage
	}
	defer rows.Close()
	totals := map[string]int{}
	for rows.Next() {
		var name string
		var n int
		if err = rows.Scan(&name, &n); err != nil {
			return result, errStorage
		}
		totals[name] = n
	}
	if rows.Err() != nil {
		return result, errStorage
	}
	for k, n := range t.pending {
		if k.day >= from && k.day <= to {
			totals[k.name] += n
		}
	}
	for name, n := range totals {
		if cat := t.settings.category(name); cat != "ignore" {
			result.Rows = append(result.Rows, Usage{name, cat, n})
		}
	}
	return result, nil
}

func (t *tracker) clear() error {
	tx, err := t.db.Begin()
	if err != nil {
		return errStorage
	}
	defer tx.Rollback()
	if _, err := tx.Exec("DELETE FROM usage; DELETE FROM app_icons"); err != nil || tx.Commit() != nil {
		return errStorage
	}
	clear(t.icons)
	t.iconVersion++
	t.lastIconMiss = ""
	clear(t.pending)
	t.unsaved = 0
	t.island = nil
	return t.setRunning(false, time.Now())
}

func (t *tracker) close() {
	t.setRunning(false, time.Now())
	t.db.Close()
}
