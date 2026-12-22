package history

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// HistoryMeta describes one saved snapshot file in the local history store.
type HistoryMeta struct {
	ID             string `json:"id"`
	Label          string `json:"label"`
	GeneratedAt    string `json:"generated_at"`
	OSName         string `json:"os_name"`
	Platform       string `json:"platform,omitempty"`
	HealthScore    int    `json:"health_score"`
	ToolsInstalled int    `json:"tools_installed"`
	ToolsTotal     int    `json:"tools_total"`
	FilePath       string `json:"file_path"`
}

type storedRecord struct {
	Meta     HistoryMeta     `json:"meta"`
	Snapshot json.RawMessage `json:"snapshot"`
}

type snapHeader struct {
	GeneratedAt string `json:"generated_at"`
	System      struct {
		OSName   string `json:"os_name"`
		Platform string `json:"platform"`
	} `json:"system"`
	Summary struct {
		HealthScore    int `json:"health_score"`
		ToolsInstalled int `json:"tools_installed"`
		ToolsTotal     int `json:"tools_total"`
	} `json:"summary"`
}

// DefaultDir returns ~/.serixenv/history.
func DefaultDir() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ".serixenv-history"
	}
	return filepath.Join(home, ".serixenv", "history")
}

// Save stores a serialized snapshot JSON document with metadata in dir.
func Save(dir string, snapJSON []byte, label string) (HistoryMeta, error) {
	if dir == "" {
		dir = DefaultDir()
	}
	var hdr snapHeader
	if err := json.Unmarshal(snapJSON, &hdr); err != nil {
		return HistoryMeta{}, fmt.Errorf("parse snapshot header: %w", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return HistoryMeta{}, fmt.Errorf("create history dir: %w", err)
	}
	ts := time.Now().UTC().Format("20060102-150405.000")
	slug := sanitizeLabel(label)
	id := ts
	if slug != "" {
		id = ts + "-" + slug
	}
	filePath := filepath.Join(dir, id+".json")
	meta := HistoryMeta{
		ID:             id,
		Label:          nonEmpty(strings.TrimSpace(label), hdr.System.OSName),
		GeneratedAt:    hdr.GeneratedAt,
		OSName:         hdr.System.OSName,
		Platform:       hdr.System.Platform,
		HealthScore:    hdr.Summary.HealthScore,
		ToolsInstalled: hdr.Summary.ToolsInstalled,
		ToolsTotal:     hdr.Summary.ToolsTotal,
		FilePath:       filePath,
	}
	rec := storedRecord{
		Meta:     meta,
		Snapshot: json.RawMessage(snapJSON),
	}
	payload, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return HistoryMeta{}, err
	}
	if err := os.WriteFile(filePath, append(payload, '\n'), 0o600); err != nil {
		return HistoryMeta{}, err
	}
	return meta, nil
}

// List returns saved snapshot metadata sorted newest first.
func List(dir string) ([]HistoryMeta, error) {
	if dir == "" {
		dir = DefaultDir()
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []HistoryMeta{}, nil
		}
		return nil, err
	}
	items := make([]HistoryMeta, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		full := filepath.Join(dir, entry.Name())
		b, rErr := os.ReadFile(full)
		if rErr != nil {
			continue
		}
		var rec storedRecord
		if jErr := json.Unmarshal(b, &rec); jErr == nil && rec.Meta.ID != "" {
			rec.Meta.FilePath = full
			items = append(items, rec.Meta)
		}
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].ID > items[j].ID
	})
	return items, nil
}

// Load returns the raw snapshot JSON payload for a given history ID.
func Load(dir string, id string) ([]byte, error) {
	if dir == "" {
		dir = DefaultDir()
	}
	cleanID := strings.TrimSuffix(filepath.Base(id), ".json")
	full := filepath.Join(dir, cleanID+".json")
	b, err := os.ReadFile(full)
	if err != nil {
		return nil, err
	}
	var rec storedRecord
	if err := json.Unmarshal(b, &rec); err != nil {
		return nil, err
	}
	return rec.Snapshot, nil
}

func sanitizeLabel(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '_':
			b.WriteByte('-')
		}
		if b.Len() >= 24 {
			break
		}
	}
	return strings.Trim(b.String(), "-")
}

func nonEmpty(v, fallback string) string {
	if v != "" {
		return v
	}
	return fallback
}
