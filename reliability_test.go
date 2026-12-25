package main

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"
)

func TestPowerNotifications(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		app, opts := desktopOptions("", "PowerTest")
		tr, err := openTracker(":memory:")
		check(t, err)
		app.store = tr
		defer opts.OnShutdown(nil)
		opts.Windows.OnSuspend()
		opts.Windows.OnResume()
		synctest.Wait()
		if app.power.Load() != awake || tr.running || app.sampler != nil || tr.state != "paused" {
			t.Fatal("resume started recording without consent")
		}

		// Keep both observations on the same local date in every CI time zone.
		now := time.Now()
		time.Sleep(time.Date(now.Year(), now.Month(), now.Day()+1, 9, 0, 0, 0, time.Local).Sub(now))
		check(t, app.SetRunning(true))
		tr.tick(time.Now().Add(time.Second), "code", "active")
		_, err = tr.db.Exec("PRAGMA query_only = ON")
		check(t, err)
		opts.Windows.OnSuspend()
		synctest.Wait()
		if !tr.running || tr.current != "" || tr.streak != 0 || tr.writeErr == nil || tr.unsaved != 1 {
			t.Fatal("suspend lost pending data, warning or recording preference")
		}
		// Only the virtual clock advances. Never sample the host's foreground window.
		time.Sleep(8 * time.Hour)
		_, err = tr.db.Exec("PRAGMA query_only = OFF")
		check(t, err)
		opts.Windows.OnResume()
		synctest.Wait()
		if app.power.Load() != awake || !tr.running || tr.state != "waiting" || tr.writeErr != nil ||
			tr.unsaved != 0 || !tr.last.Equal(time.Now()) || total(t, tr, time.Now(), "day") != 1 {
			t.Fatal("resume did not retry exactly once and reset the observation clock")
		}
		tr.tick(time.Now().Add(time.Second), "code", "active")
		app.mu.Lock()
		opts.Windows.OnSuspend()
		opts.Windows.OnResume()
		app.mu.Unlock()
		synctest.Wait()
		if app.power.Load() != awake || tr.streak != 0 || tr.unsaved != 0 || total(t, tr, time.Now(), "day") != 2 {
			t.Fatal("rapid power transitions left a stale streak or incorrect total")
		}
		opts.Windows.OnSuspend()
		synctest.Wait()
		check(t, app.SetRunning(false))
		opts.Windows.OnResume()
		synctest.Wait()
		if tr.running || tr.state != "paused" {
			t.Fatal("resume undid a manual pause")
		}
	})
}

func TestUpgradeFromV02(t *testing.T) {
	path := filepath.Join(t.TempDir(), "activity.db")
	db, err := sql.Open("sqlite", path)
	check(t, err)
	// Create the pre-island schema independently of the current initializer.
	_, err = db.Exec(`CREATE TABLE usage(day TEXT NOT NULL, name TEXT NOT NULL, seconds INTEGER NOT NULL, PRIMARY KEY(day,name));
		CREATE TABLE preferences(id INTEGER PRIMARY KEY CHECK(id=1), value TEXT NOT NULL);
		INSERT INTO preferences VALUES(1,'{"language":"en","idleMinutes":7,"hourly":42.5,"leave":"19:30","categories":{"chrome":"focus","steam":"ignore"}}');
		INSERT INTO usage VALUES ('2026-05-31','chrome',90),('2026-06-01','chrome',60),('2026-06-01','steam',25);`)
	check(t, err)
	check(t, db.Close())
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.Local)
	tr, err := openTracker(path)
	check(t, err)
	s, err := tr.snapshot(now, "island")
	check(t, err)
	p := s.Settings
	if s.Running || p.Language != "en" || p.Hourly != 42.5 || p.IdleMinutes != 7 || p.Leave != "19:30" ||
		p.Sky != "auto" || p.Quiet || *s.Today != (Totals{Focus: 60}) || *s.Lifetime != (Totals{Focus: 150}) {
		t.Fatal(s)
	}
	p.Sky, p.Quiet = "night", true
	p.Categories = map[string]string{"chrome": p.Categories["chrome"]}
	check(t, tr.save(p))
	tr.close()
	tr, err = openTracker(path)
	check(t, err)
	defer tr.close()
	s, err = tr.snapshot(now, "island")
	check(t, err)
	if s.Settings.Sky != "night" || !s.Settings.Quiet || *s.Lifetime != (Totals{Focus: 150, Break: 25}) ||
		total(t, tr, now, "day") != 85 {
		t.Fatal(s)
	}
}

func TestEightHoursAcrossMidnight(t *testing.T) {
	tr, err := openTracker(":memory:")
	check(t, err)
	defer tr.close()
	start := time.Date(2026, 5, 31, 20, 0, 0, 0, time.Local)
	check(t, tr.setRunning(true, start))
	apps := []string{"code", "steam", "chrome"}
	for i := 1; i <= 8*3600; i++ {
		now := start.Add(time.Duration(i) * time.Second)
		tr.tick(now, apps[(i-1)/60%len(apps)], "active")
		if i%10 == 0 {
			check(t, tr.flush())
		}
		if i%137 == 0 {
			s, err := tr.snapshot(now, "island")
			check(t, err)
			sum := s.Lifetime
			if sum.Focus+sum.Break+sum.Other != i {
				t.Fatalf("cache drift at second %d: %+v", i, sum)
			}
		}
	}
	end := start.Add(8 * time.Hour)
	for _, period := range []string{"day", "week", "month"} {
		if total(t, tr, start, period) != 14399 || total(t, tr, end, period) != 14401 {
			t.Fatalf("incorrect midnight split for %s", period)
		}
	}
	s, err := tr.snapshot(end, "island")
	check(t, err)
	if *s.Lifetime != (Totals{Focus: 9600, Break: 9600, Other: 9600}) || len(tr.pending) != 0 {
		t.Fatal(s)
	}
}

func TestRetryFailedPauseWithoutDoubleCounting(t *testing.T) {
	tr, err := openTracker(":memory:")
	check(t, err)
	defer tr.close()
	start := time.Date(2026, 6, 1, 9, 0, 0, 0, time.Local)
	check(t, tr.setRunning(true, start))
	tr.tick(start.Add(time.Second), "code", "active")
	tr.tick(start.Add(2*time.Second), "steam", "active")
	_, err = tr.db.Exec("PRAGMA query_only = ON")
	check(t, err)
	if tr.setRunning(false, start.Add(3*time.Second)) == nil {
		t.Fatal("write failure not reported")
	}
	s, err := tr.snapshot(start, "island")
	check(t, err)
	if !s.Warning || s.Running || tr.unsaved != 2 || *s.Lifetime != (Totals{Focus: 1, Break: 1}) {
		t.Fatal(s)
	}
	_, err = tr.db.Exec("PRAGMA query_only = OFF")
	check(t, err)
	check(t, tr.setRunning(false, start.Add(4*time.Second)))
	after, err := tr.snapshot(start, "island")
	check(t, err)
	if after.Warning || tr.unsaved != 0 || *after.Lifetime != *s.Lifetime || total(t, tr, start, "day") != 2 {
		t.Fatal(after)
	}
}

func TestRecoveryWithoutShutdownFlush(t *testing.T) {
	path := filepath.Join(t.TempDir(), "recovery.db")
	tr, err := openTracker(path)
	check(t, err)
	start := time.Date(2026, 6, 1, 9, 0, 0, 0, time.Local)
	settings := tr.settings
	settings.Sky, settings.Quiet = "night", true
	check(t, tr.save(settings))
	check(t, tr.setRunning(true, start))
	for i := 1; i <= 19; i++ {
		tr.tick(start.Add(time.Duration(i)*time.Second), "code", "active")
		if i == 10 {
			check(t, tr.flush())
		}
	}
	// Drop the in-memory tail without calling tracker.close, as on process loss.
	check(t, tr.db.Close())
	reopened, err := openTracker(path)
	check(t, err)
	defer reopened.close()
	s, err := reopened.snapshot(start, "island")
	check(t, err)
	if s.Running || s.Settings.Sky != "night" || !s.Settings.Quiet || s.Lifetime.Focus != 10 || total(t, reopened, start, "day") != 10 {
		t.Fatal(s)
	}
}

func BenchmarkIslandHistory(b *testing.B) {
	tr, err := openTracker(":memory:")
	if err != nil {
		b.Fatal(err)
	}
	defer tr.close()
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.Local)
	tx, err := tr.db.Begin()
	if err != nil {
		b.Fatal(err)
	}
	for day := 0; day < 365; day++ {
		date := now.AddDate(0, 0, -day).Format(time.DateOnly)
		for app := 0; app < 100; app++ {
			if _, err := tx.Exec("INSERT INTO usage VALUES(?,?,300)", date, fmt.Sprintf("app%d", app)); err != nil {
				b.Fatal(err)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		b.Fatal(err)
	}
	if _, err := tr.islandTotals(now.Format(time.DateOnly)); err != nil {
		b.Fatal(err)
	}
	for _, period := range []string{"live", "island", "uncached"} {
		b.Run(period, func(b *testing.B) {
			for b.Loop() {
				query := period
				if period == "uncached" {
					tr.island = nil
					query = "island"
				}
				if _, err := tr.snapshot(now, query); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
