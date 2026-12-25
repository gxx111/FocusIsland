package main

import (
	"database/sql"
	"strings"
	"time"
)

const maxIcons = 256
const iconPrefix = "data:image/png;base64,"

func (t *tracker) loadIcons() {
	rows, err := t.db.Query(`SELECT name,image FROM app_icons WHERE length(image)<=8192 ORDER BY rowid DESC LIMIT ?`, maxIcons)
	if err != nil {
		return // Optional cache failures must not prevent tracking.
	}
	defer rows.Close()
	for rows.Next() {
		var name, image string
		if rows.Scan(&name, &image) == nil && strings.HasPrefix(image, iconPrefix) && t.settings.category(name) != "ignore" {
			t.icons[name] = image
		}
	}
	if len(t.icons) > 0 {
		t.iconVersion++
	}
}

func (t *tracker) observeIcon(now time.Time, name string, read func(string) string) {
	if t.icons[name] != "" || t.settings.category(name) == "ignore" ||
		(name == t.lastIconMiss && now.Before(t.retryIconAt)) {
		return
	}
	image := read(name)
	if image == "" {
		t.lastIconMiss, t.retryIconAt = name, now.Add(30*time.Second)
		return
	}
	if len(t.icons) >= maxIcons {
		for old := range t.icons {
			delete(t.icons, old)
			break
		}
	}
	t.icons[name] = image
	t.iconVersion++
	if t.settings.RememberIcons {
		// Cache writes are independent of the usage transaction.
		_, _ = t.db.Exec(`INSERT OR REPLACE INTO app_icons VALUES(?,?);
			DELETE FROM app_icons WHERE rowid NOT IN (SELECT rowid FROM app_icons ORDER BY rowid DESC LIMIT 256)`, name, image)
	}
}

// Commit opt-in and deletion together with the user's preferences.
func (t *tracker) saveIconPreferences(tx *sql.Tx, s Settings) error {
	if !s.RememberIcons {
		_, err := tx.Exec("DELETE FROM app_icons")
		return err
	}
	if !t.settings.RememberIcons {
		for name, image := range t.icons {
			if s.category(name) != "ignore" {
				if _, err := tx.Exec("INSERT OR REPLACE INTO app_icons VALUES(?,?)", name, image); err != nil {
					return err
				}
			}
		}
	}
	for name, category := range s.Categories {
		if category == "ignore" {
			if _, err := tx.Exec("DELETE FROM app_icons WHERE name=?", name); err != nil {
				return err
			}
		}
	}
	return nil
}
