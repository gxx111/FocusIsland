package main

import (
	"bytes"
	"encoding/base64"
	"encoding/csv"
	"errors"
	"image/png"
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
var errCard = errors.New("保存明信片失败，请选择可写的 PNG 文件")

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

func saveCSV(path string, data []byte) error {
	return writeExport(path, ".csv", data, errExport)
}

// Replace only a completed export, never truncate a chosen file on failed writes.
func writeExport(path, ext string, data []byte, failure error) error {
	if !strings.EqualFold(filepath.Ext(path), ext) {
		return failure
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".focusisland-*.tmp")
	if err != nil {
		return failure
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if closeErr := f.Close(); err != nil || closeErr != nil {
		return failure
	}
	if os.Rename(f.Name(), path) != nil {
		return failure
	}
	return nil
}

// Re-encode the fixed-size canvas so arbitrary metadata is never exported.
func postcardPNG(encoded string) ([]byte, error) {
	if len(encoded) > 5<<20 {
		return nil, errCard
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, errCard
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil || cfg.Width != 864 || cfg.Height != 864 {
		return nil, errCard
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, errCard
	}
	var buf bytes.Buffer
	if png.Encode(&buf, img) != nil {
		return nil, errCard
	}
	return buf.Bytes(), nil
}

func (a *App) SavePostcard(encoded string) (bool, error) {
	data, err := postcardPNG(encoded)
	if err != nil {
		return false, err
	}
	a.mu.Lock()
	title := "保存岛屿明信片"
	if a.store != nil && a.store.settings.Language == "en" {
		title = "Save island postcard"
	}
	a.mu.Unlock()
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title: title, DefaultFilename: "FocusIsland-" + time.Now().Format(time.DateOnly) + ".png",
		Filters: []runtime.FileFilter{{DisplayName: "PNG", Pattern: "*.png"}},
	})
	if err != nil {
		return false, errCard
	}
	if path == "" {
		return false, nil
	}
	if err = writeExport(path, ".png", data, errCard); err != nil {
		return false, err
	}
	return true, nil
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
