package main

import (
	"path/filepath"
	"testing"
	"time"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func total(t *testing.T, tr *tracker, now time.Time, period string) int {
	t.Helper()
	s, err := tr.snapshot(now, period)
	check(t, err)
	sum := 0
	for _, r := range s.Rows {
		sum += r.Seconds
	}
	return sum
}

func TestPauseIdleAndSuspend(t *testing.T) {
	tr, err := openTracker(":memory:")
	check(t, err)
	defer tr.close()
	now := time.Now().Truncate(24 * time.Hour)
	tr.tick(now, "code", "active")
	if tr.running || tr.unsaved != 0 {
		t.Fatal("collection started without consent")
	}
	check(t, tr.setRunning(true, now))
	for _, v := range []struct {
		second      int
		name, state string
	}{
		{1, "code", "active"}, {2, "code", "active"}, {3, "", "idle"},
		{4, "chrome", "active"}, {120, "chrome", "active"}, {121, "chrome", "active"},
	} {
		tr.tick(now.Add(time.Duration(v.second)*time.Second), v.name, v.state)
	}
	if tr.streak != 1 || tr.unsaved != 4 {
		t.Fatalf("streak %d, unsaved %d", tr.streak, tr.unsaved)
	}
	check(t, tr.setRunning(false, now))
	tr.tick(now.Add(122*time.Second), "code", "active")
	if total(t, tr, now, "day") != 4 || tr.unsaved != 0 {
		t.Fatal("incorrect pause total")
	}
}

func TestCalendarBoundaries(t *testing.T) {
	tr, err := openTracker(":memory:")
	check(t, err)
	defer tr.close()
	// Monday and first day of a new month.
	now := time.Date(2026, 6, 1, 0, 0, 0, 0, time.Local)
	check(t, tr.setRunning(true, now.Add(-2*time.Second)))
	tr.tick(now.Add(-time.Second), "code", "active")
	check(t, tr.flush())
	tr.tick(now, "code", "active")
	for _, period := range []string{"day", "week", "month"} {
		if total(t, tr, now, period) != 1 {
			t.Fatal(period)
		}
	}
	if total(t, tr, now.AddDate(0, 0, 6), "week") != 1 {
		t.Fatal("Sunday should include Monday")
	}
	if total(t, tr, now.AddDate(0, 0, 7), "week") != 0 {
		t.Fatal("new week includes last week")
	}
	if _, err := tr.snapshot(now, "year"); err == nil {
		t.Fatal("invalid period accepted")
	}
}

func TestPersistenceReclassificationIgnoreAndClear(t *testing.T) {
	path := filepath.Join(t.TempDir(), "activity.db")
	tr, err := openTracker(path)
	check(t, err)
	now := time.Date(2026, 12, 25, 8, 0, 0, 0, time.Local)
	check(t, tr.setRunning(true, now))
	tr.tick(now.Add(time.Second), "chrome", "active")
	settings := tr.settings
	settings.Categories = map[string]string{"chrome": "focus"}
	settings.Hourly = 65
	check(t, tr.save(settings))
	tr.close()
	tr, err = openTracker(path)
	check(t, err)
	defer tr.close()
	s, err := tr.snapshot(now, "day")
	check(t, err)
	if s.Running || s.Settings.Hourly != 65 || len(s.Rows) != 1 || s.Rows[0].Category != "focus" {
		t.Fatal(s)
	}
	settings.Categories = map[string]string{"chrome": "ignore"}
	check(t, tr.save(settings))
	check(t, tr.setRunning(true, now))
	tr.tick(now.Add(time.Second), "chrome", "active")
	if tr.state != "ignored" || total(t, tr, now, "day") != 0 {
		t.Fatal("not ignored")
	}
	settings.Categories = map[string]string{}
	check(t, tr.save(settings))
	if total(t, tr, now, "day") != 1 {
		t.Fatal("restored total incorrect")
	}
	tr.tick(now.Add(2*time.Second), "code", "active")
	check(t, tr.clear())
	if tr.running || total(t, tr, now, "month") != 0 {
		t.Fatal("clear left data")
	}
}

func TestInvalidSettings(t *testing.T) {
	tr, err := openTracker(":memory:")
	check(t, err)
	defer tr.close()
	for _, mutate := range []func(*Settings){
		func(s *Settings) { s.Sky = "unexpected" },
		func(s *Settings) { s.Hourly = -1 }, func(s *Settings) { s.IdleMinutes = 0 },
		func(s *Settings) { s.Leave = "25:89" }, func(s *Settings) { s.Categories = map[string]string{"test": "unknown"} },
	} {
		s := tr.settings
		mutate(&s)
		if tr.save(s) == nil {
			t.Fatal("invalid settings accepted")
		}
	}
}

func TestIslandUsesHistoryOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "island.db")
	tr, err := openTracker(path)
	check(t, err)
	now := time.Date(2026, 6, 1, 0, 0, 0, 0, time.Local)
	check(t, tr.setRunning(true, now.Add(-2*time.Second)))
	tr.tick(now.Add(-time.Second), "code", "active")
	yesterday, err := tr.snapshot(now.Add(-time.Second), "island")
	check(t, err)
	if *yesterday.Today != (Totals{Focus: 1}) {
		t.Fatal(yesterday)
	}
	tr.tick(now, "steam", "active")
	first, err := tr.snapshot(now, "island")
	check(t, err)
	if len(first.Rows) != 0 || *first.Today != (Totals{Break: 1}) || *first.Lifetime != (Totals{Focus: 1, Break: 1}) {
		t.Fatal(first)
	}
	tr.tick(now.Add(time.Second), "code", "active")
	check(t, tr.flush())
	if first.Lifetime.Focus != 1 || first.Today.Focus != 0 {
		t.Fatal("snapshot changed after return")
	}
	ensure := func(expected, today Totals) {
		t.Helper()
		got, err := tr.snapshot(now, "island")
		check(t, err)
		if *got.Lifetime != expected || *got.Today != today {
			t.Fatalf("got lifetime %+v, today %+v", got.Lifetime, got.Today)
		}
	}
	ensure(Totals{Focus: 2, Break: 1}, Totals{Focus: 1, Break: 1})
	tr.close()
	tr, err = openTracker(path)
	check(t, err)
	defer tr.close()
	ensure(Totals{Focus: 2, Break: 1}, Totals{Focus: 1, Break: 1})
	s := tr.settings
	s.Categories = map[string]string{"code": "ignore", "steam": "other"}
	check(t, tr.save(s))
	ensure(Totals{Other: 1}, Totals{Other: 1})
	check(t, tr.clear())
	ensure(Totals{}, Totals{})
}
