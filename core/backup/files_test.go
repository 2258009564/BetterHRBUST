package backup

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteNewBackupPreservesExistingAndReadsActualFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "backup.json")
	appearance := "dark"
	f := File{Format: Format, Version: Version, Appearance: &appearance}
	if err := WriteNewFile(path, f); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	appearance = "light"
	if err := WriteNewFile(path, f); err == nil {
		t.Fatal("existing file overwritten")
	}
	after, err := os.ReadFile(path)
	if err != nil || string(original) != string(after) {
		t.Fatal("existing contents were changed")
	}
	read, err := ReadFile(path)
	if err != nil || *read.Appearance != "dark" {
		t.Fatal("read failed")
	}
	large := filepath.Join(t.TempDir(), "large.json")
	if err := os.WriteFile(large, make([]byte, MaxBytes+1), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFile(large); err == nil {
		t.Fatal("oversize accepted")
	}
}
