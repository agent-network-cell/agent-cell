package identity

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPersistentIdentity(t *testing.T) {
	dir := t.TempDir()
	a, err := Init(dir, "alpha")
	if err != nil {
		t.Fatal(err)
	}
	b, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != b.ID || !bytes.Equal(a.PublicKey, b.PublicKey) || b.Name != "alpha" {
		t.Fatal("identity changed")
	}
	if _, err := Init(dir, "beta"); err == nil {
		t.Fatal("overwrote identity")
	}
	c, err := Load(dir)
	if err != nil || c.ID != a.ID {
		t.Fatal("identity was damaged", err)
	}
	d, err := Init(t.TempDir(), "alpha")
	if err != nil || d.ID == a.ID {
		t.Fatal("distinct nodes must have distinct IDs", err)
	}
	if runtime.GOOS != "windows" {
		fi, err := os.Stat(filepath.Join(dir, filename))
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().Perm() != 0600 {
			t.Fatal("insecure file permissions", fi.Mode())
		}
	}
}
func TestInvalidRecord(t *testing.T) {
	dir := t.TempDir()
	if _, err := Init(dir, "\n"); err == nil {
		t.Fatal("accepted invalid name")
	}
	if err := os.WriteFile(filepath.Join(dir, filename), []byte(`{"version":1,"name":"x","seed":"AA=="}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil {
		t.Fatal("accepted corrupt identity")
	}
}
