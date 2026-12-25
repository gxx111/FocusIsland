package main

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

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
