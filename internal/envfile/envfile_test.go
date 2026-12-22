package envfile

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParseEnv(t *testing.T) {
	raw := `
# comment line
export API_URL="https://api.example.com"
SINGLE='value with # hash'
PLAIN=hello world # inline comment
EMPTY=
QUOTED_ESC="line1\nline2\"ok\""
NO_SPACE_HASH=abc#def
`
	got := ParseEnv(raw)
	want := map[string]string{
		"API_URL":       "https://api.example.com",
		"SINGLE":        "value with # hash",
		"PLAIN":         "hello world",
		"EMPTY":         "",
		"QUOTED_ESC":    "line1\nline2\"ok\"",
		"NO_SPACE_HASH": "abc#def",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseEnv mismatch:\ngot:  %#v\nwant: %#v", got, want)
	}
}

func TestRedactValue(t *testing.T) {
	if RedactValue("") != "" {
		t.Fatal("expected empty string to stay empty")
	}
	secret := "sk_live_supersecret999"
	redacted := RedactValue(secret)
	if redacted != "<redacted:22ch>" {
		t.Fatalf("got %q, want <redacted:22ch>", redacted)
	}
	if strings.Contains(redacted, "sk_") || strings.Contains(redacted, "999") {
		t.Fatalf("redacted value leaked characters: %q", redacted)
	}
}

func TestAuditDir(t *testing.T) {
	dir := t.TempDir()
	example := "DATABASE_URL=\nAPI_KEY=\nPORT=3000\n"
	target := "DATABASE_URL=postgres://localhost/db\nAPI_KEY=\nEXTRA_FLAG=true\n"
	if err := os.WriteFile(filepath.Join(dir, ".env.example"), []byte(example), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(target), 0o600); err != nil {
		t.Fatal(err)
	}

	res, err := AuditDir(dir)
	if err != nil {
		t.Fatalf("AuditDir failed: %v", err)
	}
	if res.TargetFile != ".env" || res.Matched != 2 {
		t.Fatalf("unexpected target/matched: %+v", res)
	}
	if !reflect.DeepEqual(res.Missing, []string{"PORT"}) {
		t.Fatalf("got missing %v, want [PORT]", res.Missing)
	}
	if !reflect.DeepEqual(res.Extra, []string{"EXTRA_FLAG"}) {
		t.Fatalf("got extra %v, want [EXTRA_FLAG]", res.Extra)
	}
	if !reflect.DeepEqual(res.Empty, []string{"API_KEY"}) {
		t.Fatalf("got empty %v, want [API_KEY]", res.Empty)
	}
}

func TestAuditDirFallbackAndMissingExample(t *testing.T) {
	emptyDir := t.TempDir()
	if _, err := AuditDir(emptyDir); err == nil {
		t.Fatal("expected error when .env.example is missing")
	}

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env.example"), []byte("A=1\nB=2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env.local"), []byte("A=ok\nB=ok\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := AuditDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.TargetFile != ".env.local" || res.Matched != 2 || len(res.Missing) != 0 {
		t.Fatalf("unexpected .env.local audit: %+v", res)
	}
}

func TestDiffEnvFilesRedacted(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.env")
	b := filepath.Join(dir, "b.env")
	if err := os.WriteFile(a, []byte("KEEP=same\nCHANGE=oldsecret\nREMOVE=gone12\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("KEEP=same\nCHANGE=newsecret!\nADD=fresh\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	items, err := DiffEnvFiles(a, b)
	if err != nil {
		t.Fatalf("DiffEnvFiles failed: %v", err)
	}
	want := []EnvDiffItem{
		{Key: "ADD", Kind: "added", Before: "", After: "<redacted:5ch>"},
		{Key: "CHANGE", Kind: "changed", Before: "<redacted:9ch>", After: "<redacted:10ch>"},
		{Key: "REMOVE", Kind: "removed", Before: "<redacted:6ch>", After: ""},
	}
	if !reflect.DeepEqual(items, want) {
		t.Fatalf("DiffEnvFiles mismatch:\ngot:  %#v\nwant: %#v", items, want)
	}
}

func TestDiffEnvDetailedAndProcessAuditV2(t *testing.T) {
	rep := DiffEnvDetailed(
		map[string]string{"PORT": "3000", "JWT_SECRET": "old", "KEEP": "1"},
		map[string]string{"PORT": "3001", "JWT_SECRET": "changeme", "API_TOKEN": "", "KEEP": "1"},
	)
	if rep.Added != 1 || rep.Changed != 2 || rep.Unchanged != 1 {
		t.Fatalf("unexpected counts: %+v", rep)
	}
	if !reflect.DeepEqual(rep.EmptyKeys, []string{"API_TOKEN"}) {
		t.Fatalf("unexpected empty keys: %+v", rep.EmptyKeys)
	}
	if !reflect.DeepEqual(rep.WeakDefaults, []string{"JWT_SECRET"}) {
		t.Fatalf("unexpected weak defaults: %+v", rep.WeakDefaults)
	}
	md := FormatEnvDiffMarkdown(".env.example", ".env", rep)
	if !strings.Contains(md, "values always redacted") || strings.Contains(md, "changeme") {
		t.Fatalf("unexpected markdown output: %s", md)
	}

	dir := t.TempDir()
	ex := filepath.Join(dir, ".env.example")
	if err := os.WriteFile(ex, []byte("OK=1\nMISS=2\nEMPTY=3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	procRes, err := AuditProcessEnv(ex, func(k string) (string, bool) {
		switch k {
		case "OK":
			return "val", true
		case "EMPTY":
			return "  ", true
		default:
			return "", false
		}
	})
	if err != nil {
		t.Fatalf("AuditProcessEnv failed: %v", err)
	}
	if !reflect.DeepEqual(procRes.Missing, []string{"MISS"}) || !reflect.DeepEqual(procRes.Empty, []string{"EMPTY"}) {
		t.Fatalf("unexpected process audit: %+v", procRes)
	}
}
