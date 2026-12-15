package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPruneAutoBackupsKeepsNewestAndManual(t *testing.T) {
	dir := t.TempDir()
	base := time.Now().Add(-time.Hour)
	files := []string{
		autoBackupPrefix + "old.zip",
		autoBackupPrefix + "middle.zip",
		autoBackupPrefix + "new.zip",
		manualBackupPrefix + "manual.zip",
	}
	for i, name := range files {
		full := filepath.Join(dir, name)
		if err := os.WriteFile(full, []byte("x"), 0600); err != nil {
			t.Fatal(err)
		}
		ts := base.Add(time.Duration(i) * time.Minute)
		if err := os.Chtimes(full, ts, ts); err != nil {
			t.Fatal(err)
		}
	}
	removed, err := pruneAutoBackups(dir, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) != 1 || removed[0] != autoBackupPrefix+"old.zip" {
		t.Fatalf("removed=%v", removed)
	}
	for _, name := range []string{autoBackupPrefix + "middle.zip", autoBackupPrefix + "new.zip", manualBackupPrefix + "manual.zip"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatalf("%s should remain: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, autoBackupPrefix+"old.zip")); !os.IsNotExist(err) {
		t.Fatalf("oldest auto backup should be removed, err=%v", err)
	}
}

func TestFileSHA256(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "x.txt")
	if err := os.WriteFile(p, []byte("abc"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := fileSHA256(p)
	if err != nil {
		t.Fatal(err)
	}
	const want = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if got != want {
		t.Fatalf("sha=%s, want %s", got, want)
	}
}
