package history

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestSaveListLoadHistory(t *testing.T) {
	dir := t.TempDir()
	snap1 := []byte(`{"schema":"serixenv/v1","generated_at":"2026-12-22T10:00:00Z","system":{"os_name":"Fedora 45","platform":"linux"},"summary":{"health_score":86,"tools_installed":13,"tools_total":15}}`)
	snap2 := []byte(`{"schema":"serixenv/v1","generated_at":"2026-12-22T12:00:00Z","system":{"os_name":"Windows 11","platform":"windows"},"summary":{"health_score":91,"tools_installed":14,"tools_total":15}}`)

	m1, err := Save(dir, snap1, "Baseline WSL")
	if err != nil {
		t.Fatalf("Save 1 failed: %v", err)
	}
	m2, err := Save(dir, snap2, "Win Native")
	if err != nil {
		t.Fatalf("Save 2 failed: %v", err)
	}

	items, err := List(dir)
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(items))
	}
	if items[0].ID != m2.ID || items[1].ID != m1.ID {
		t.Fatalf("expected newest-first ordering: got %+v", items)
	}
	if items[0].Platform != "windows" || items[0].HealthScore != 91 {
		t.Fatalf("unexpected meta for item 0: %+v", items[0])
	}

	loaded, err := Load(dir, m1.ID)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, loaded); err != nil {
		t.Fatalf("compact failed: %v", err)
	}
	if !bytes.Equal(compact.Bytes(), snap1) {
		t.Fatalf("loaded payload mismatch: %s", compact.String())
	}
}
