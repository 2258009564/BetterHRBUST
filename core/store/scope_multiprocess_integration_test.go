package store

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/Glassous/BetterHRBUST/core/model"
)

func TestScopedEditProcessChild(t *testing.T) {
	dir := os.Getenv("BTH_SCOPE_EDIT_DIR")
	if dir == "" {
		t.Skip("subprocess helper")
	}
	w := NewWriter(dir)
	w.ports = []int{0}
	if err := os.WriteFile(filepath.Join(dir, "scope-edit-ready"), []byte("ready"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, err := w.UpsertCustomCourse(model.CustomCourseRecord{
		AcademicScope: os.Getenv("BTH_SCOPE_EXPECTED"), ID: "synthetic-late-draft",
		CourseName: "Synthetic stale course", Week: 3, Day: 2, SlotPeriod: 4,
	})
	if err == nil {
		t.Fatal("old-account course was accepted")
	}
	if err := os.WriteFile(filepath.Join(dir, "scope-edit-rejected"), []byte("rejected"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestScopedProcessEditRechecksOwnerAfterWaitingForFileLock(t *testing.T) {
	dir := t.TempDir()
	w := NewWriter(dir)
	w.ports = []int{0}
	scopeA := putScope(t, w, "SYNTHETIC-A", "internal-a", "2026", "1", true)
	if _, _, err := w.UpsertCustomCourse(model.CustomCourseRecord{AcademicScope: scopeA, ID: "synthetic-owner-a", CourseName: "Synthetic A course", Week: 3, Day: 2, SlotPeriod: 4}); err != nil {
		t.Fatal(err)
	}
	release, err := lockStorageFile(filepath.Join(dir, StorageFileName))
	if err != nil {
		t.Fatal(err)
	}
	held := true
	defer func() {
		if held {
			release()
		}
	}()
	// A separate process starts editing while the parent owns the shared lock.
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	output := &bytes.Buffer{}
	cmd := exec.Command(bin, "-test.run=^TestScopedEditProcessChild$", "-test.count=1")
	cmd.Env = append(os.Environ(), "BTH_SCOPE_EDIT_DIR="+dir, "BTH_SCOPE_EXPECTED="+scopeA)
	cmd.Stdout, cmd.Stderr = output, output
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	waited := false
	defer func() {
		if !waited {
			_ = cmd.Process.Kill()
			<-done
		}
	}()
	deadline := time.Now().Add(20 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(dir, "scope-edit-ready")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("edit process was not ready")
		}
		time.Sleep(5 * time.Millisecond)
	}
	select {
	case err := <-done:
		waited = true
		t.Fatalf("edit passed the parent's exclusive lock: %v %s", err, output.String())
	case <-time.After(80 * time.Millisecond):
	}
	// The parent changes identity and term atomically under the same lock.
	scopeB := model.MakeAcademicScope("SYNTHETIC-B", "internal-b", "2026", "2")
	today := model.CampusDateString(time.Now())
	term := model.AcademicTermContext{Scope: scopeB, StartDate: today, ThroughDate: today}
	table := model.Timetable{CompleteGrid: true, VerifiedStudyScope: scopeB}
	encode := func(v any) string {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	if _, err := w.applyLocked(Patch{Set: map[string]string{
		model.KeyProfile:      encode(model.Profile{StudentNumber: "SYNTHETIC-B", InternalID: "internal-b"}),
		model.KeyAcademicTerm: encode(term), model.KeyTimetableCombine: encode(table), model.KeyTimetableBase: encode(table),
	}}); err != nil {
		t.Fatal(err)
	}
	release()
	held = false
	select {
	case err := <-done:
		waited = true
		if err != nil {
			t.Fatalf("child failed: %v %s", err, output.String())
		}
	case <-time.After(20 * time.Second):
		t.Fatal("edit process did not finish")
	}
	if _, err := os.Stat(filepath.Join(dir, "scope-edit-rejected")); err != nil {
		t.Fatal("child did not observe changed scope")
	}
	current, err := w.LoadTimetableOverrides()
	if err != nil || len(current.CustomCourses) != 0 {
		t.Fatalf("B sees A or an old draft: %+v %v", current, err)
	}
	putScope(t, w, "SYNTHETIC-A", "internal-a", "2026", "1", true)
	previous, err := w.LoadTimetableOverrides()
	if err != nil || len(previous.CustomCourses) != 1 || previous.CustomCourses[0].ID != "synthetic-owner-a" {
		t.Fatalf("the original A course was lost or the old draft was accepted: %+v %v", previous, err)
	}
}
