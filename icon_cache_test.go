package main

import (
	"encoding/base64"
	"path/filepath"
	"testing"
	"time"
)

func TestIconCacheConsentAndRemoval(t *testing.T) {
	path := filepath.Join(t.TempDir(), "activity.db")
	tr, err := openTracker(path)
	check(t, err)
	defer func() { tr.close() }()
	restart := func() {
		t.Helper()
		tr.close()
		reopened, err := openTracker(path)
		check(t, err)
		tr = reopened
	}
	now := time.Now()
	image := iconPrefix + base64.StdEncoding.EncodeToString(trayIcon(true)[22:])
	read := func(string) string { return image }
	tr.observeIcon(now, "code", read)
	restart()
	if tr.settings.RememberIcons || len(tr.icons) != 0 {
		t.Fatal("icons retained without opt-in")
	}
	tr.observeIcon(now, "code", read)
	s := tr.settings
	s.RememberIcons = true
	check(t, tr.save(s))
	tr.observeIcon(now, "chrome", read)
	restart()
	app := &App{store: tr}
	snap, err := app.Snapshot("day")
	check(t, err)
	icons := app.Icons()
	if snap.Running || snap.Current.Name != "" || snap.IconVersion == 0 || icons["chrome"] != image || icons["code"] != image {
		t.Fatal("paused restart missed cached icons")
	}
	delete(icons, "code")
	if app.Icons()["code"] != image {
		t.Fatal("caller modified the live cache")
	}
	s.Categories = map[string]string{"chrome": "ignore"}
	check(t, app.Save(s))
	if app.Icons()["chrome"] != "" {
		t.Fatal("ignored icon still visible")
	}
	s.Categories = map[string]string{}
	check(t, app.Save(s))
	restart()
	if len(tr.icons) != 1 || tr.icons["chrome"] != "" {
		t.Fatal("ignored icon restored from disk")
	}
	s.RememberIcons = false
	check(t, tr.save(s))
	restart()
	s.RememberIcons = true
	check(t, tr.save(s))
	restart()
	if len(tr.icons) != 0 {
		t.Fatal("disabling persistence left icons on disk")
	}
	tr.observeIcon(now, "code", read)
	check(t, tr.clear())
	restart()
	if len(tr.icons) != 0 || !tr.settings.RememberIcons {
		t.Fatal("clear must remove cached icons and preserve settings")
	}
}

func TestRetryMissingWindowIcon(t *testing.T) {
	tr, err := openTracker(":memory:")
	check(t, err)
	defer tr.close()
	now := time.Now()
	calls := 0
	read := func(string) string {
		calls++
		if calls == 1 {
			return ""
		}
		return "icon"
	}
	for _, elapsed := range []time.Duration{0, time.Second, 31 * time.Second, time.Minute} {
		tr.observeIcon(now.Add(elapsed), "code", read)
	}
	if calls != 2 || tr.icons["code"] == "" || tr.iconVersion != 1 {
		t.Fatal("missing icon was not retried with backoff")
	}
}
