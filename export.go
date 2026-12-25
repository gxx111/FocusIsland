package main

import (
	"bytes"
	"encoding/csv"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

var errExport = errors.New("导出失败，请选择可写的 CSV 文件")

func csvName(name string) string {
	trimmed := strings.TrimLeftFunc(name, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r) || r == '\ufeff'
	})
	if strings.IndexAny(trimmed, "=+-@＝＋－＠") == 0 || strings.ContainsAny(name, "\t\r\n") {
		return "'" + name
	}
	return name
}

func usageCSV(from, to string, rows []Usage) []byte {
	var buf bytes.Buffer
	buf.WriteString("\xef\xbb\xbf")
	w := csv.NewWriter(&buf)
	w.UseCRLF = true
	_ = w.Write([]string{"from", "to", "application", "category", "seconds"})
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Seconds == rows[j].Seconds {
			return rows[i].Name < rows[j].Name
		}
		return rows[i].Seconds > rows[j].Seconds
	})
	for _, row := range rows {
		_ = w.Write([]string{from, to, csvName(row.Name), row.Category, strconv.Itoa(row.Seconds)})
	}
	w.Flush()
	return buf.Bytes()
}

// Replace only a completed CSV, never truncate the chosen file on a failed write.
func saveCSV(path string, data []byte) error {
	if !strings.EqualFold(filepath.Ext(path), ".csv") {
		return errExport
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".focusisland-*.tmp")
	if err != nil {
		return errExport
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if closeErr := f.Close(); err != nil || closeErr != nil {
		return errExport
	}
	if os.Rename(f.Name(), path) != nil {
		return errExport
	}
	return nil
}

func (a *App) Export(period string) (bool, error) {
	now := time.Now()
	from, to, err := dateRange(now, period)
	if err != nil {
		return false, err
	}
	a.mu.Lock()
	if a.store == nil {
		a.mu.Unlock()
		return false, errStorage
	}
	s, err := a.store.snapshot(now, period)
	a.mu.Unlock()
	if err != nil {
		return false, err
	}
	title := "导出应用统计"
	if s.Settings.Language == "en" {
		title = "Export app usage"
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title: title, DefaultFilename: "FocusIsland-" + from + "_" + to + ".csv",
		Filters: []runtime.FileFilter{{DisplayName: "CSV", Pattern: "*.csv"}},
	})
	if err != nil {
		return false, errExport
	}
	if path == "" {
		return false, nil
	}
	if err := saveCSV(path, usageCSV(from, to, s.Rows)); err != nil {
		return false, err
	}
	return true, nil
}
