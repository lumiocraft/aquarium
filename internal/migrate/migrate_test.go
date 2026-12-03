package migrate

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestCopyOnceCopiesAndKeepsOld(t *testing.T) {
	d := t.TempDir()
	o, n := filepath.Join(d, "Old", "config.json"), filepath.Join(d, "New", "config.json")
	write(t, o, "{\"a\":1}")
	ok, err := CopyOnce(o, n)
	if err != nil || !ok {
		t.Fatalf("want copy, got %v %v", ok, err)
	}
	if read(t, n) != "{\"a\":1}" || read(t, o) != "{\"a\":1}" {
		t.Fatal("content wrong or old file changed")
	}
}

func TestCopyOnceNeverOverwrites(t *testing.T) {
	d := t.TempDir()
	o, n := filepath.Join(d, "o.json"), filepath.Join(d, "n.json")
	write(t, o, "old")
	write(t, n, "new")
	ok, err := CopyOnce(o, n)
	if err != nil || ok {
		t.Fatalf("want no copy, got %v %v", ok, err)
	}
	if read(t, n) != "new" || read(t, o) != "old" {
		t.Fatal("a file was changed")
	}
}

func TestCopyOnceMissingOldIsNoop(t *testing.T) {
	d := t.TempDir()
	n := filepath.Join(d, "n.json")
	ok, err := CopyOnce(filepath.Join(d, "missing.json"), n)
	if err != nil || ok {
		t.Fatalf("want no-op, got %v %v", ok, err)
	}
	if _, err := os.Stat(n); !os.IsNotExist(err) {
		t.Fatal("new file should not exist")
	}
}

func TestCopyOnceSecondCallDoesNothing(t *testing.T) {
	d := t.TempDir()
	o, n := filepath.Join(d, "o"), filepath.Join(d, "x", "n")
	write(t, o, "v1")
	if ok, _ := CopyOnce(o, n); !ok {
		t.Fatal("first call should copy")
	}
	write(t, o, "v2")
	if ok, _ := CopyOnce(o, n); ok {
		t.Fatal("second call should not copy")
	}
	if read(t, n) != "v1" {
		t.Fatal("new file was overwritten")
	}
}

func fakeStore(m map[string]string) (func(string) (string, bool), func(string, string) error) {
	return func(k string) (string, bool) { v, ok := m[k]; return v, ok },
		func(k, v string) error { m[k] = v; return nil }
}

func TestCopyValueOnce(t *testing.T) {
	m := map[string]string{"LumioX": `"C:\\x.exe"`}
	get, set := fakeStore(m)
	ok, err := CopyValueOnce(get, set, "LumioX", "X")
	if err != nil || !ok {
		t.Fatalf("want copy, got %v %v", ok, err)
	}
	if m["X"] != `"C:\\x.exe"` || m["LumioX"] == "" {
		t.Fatal("value not copied or old removed")
	}
}

func TestCopyValueOnceKeepsExistingNew(t *testing.T) {
	m := map[string]string{"LumioX": "old", "X": "new"}
	get, set := fakeStore(m)
	if ok, _ := CopyValueOnce(get, set, "LumioX", "X"); ok || m["X"] != "new" {
		t.Fatal("must not overwrite")
	}
}

func TestCopyValueOnceNoOldAndSetError(t *testing.T) {
	m := map[string]string{}
	get, set := fakeStore(m)
	if ok, _ := CopyValueOnce(get, set, "LumioX", "X"); ok || len(m) != 0 {
		t.Fatal("no old value means no-op")
	}
	m["LumioX"] = "v"
	bad := func(string, string) error { return errors.New("denied") }
	if ok, err := CopyValueOnce(get, bad, "LumioX", "X"); ok || err == nil {
		t.Fatal("set error must surface")
	}
}
