package app

import (
	"encoding/json"
	"github.com/Glassous/BetterHRBUST/core/backup"
	"github.com/Glassous/BetterHRBUST/core/model"
	"github.com/Glassous/BetterHRBUST/core/store"
	"github.com/egoist/mygo"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPortableBackupDesktopFileDialogAndRestore(t *testing.T) {
	dir := t.TempDir()
	state := New(Options{DataDir: dir, ConfigPath: filepath.Join(dir, "config.json"), RunAsync: func(work func()) { work() }})
	scope := model.MakeAcademicScope("sensitive-a", "internal-a", "46", "2")
	date := model.CampusDateString(time.Now())
	table := model.Timetable{CompleteGrid: true, VerifiedStudyScope: scope}
	enc := func(v any) string { raw, _ := json.Marshal(v); return string(raw) }
	if _, err := state.Writer.Apply(store.Patch{Set: map[string]string{
		model.KeyProfile:          enc(model.Profile{StudentNumber: "sensitive-a", InternalID: "internal-a"}),
		model.KeyAcademicTerm:     enc(model.AcademicTermContext{Scope: scope, StartDate: date, ThroughDate: date}),
		model.KeyTimetableCombine: enc(table), model.KeyTimetableBase: enc(table)}}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := state.Writer.UpsertCustomCourse(model.CustomCourseRecord{AcademicScope: scope, CourseName: "已有课", Category: "lab", Day: 1, Week: 1, SlotType: "combine", SlotPeriod: 1}); err != nil {
		t.Fatal(err)
	}
	state.ReloadSnapshot()
	filename := filepath.Join(dir, "export.json")
	state.SaveFile = func(mygo.SaveDialogOptions) (string, error) { return filename, nil }
	state.OpenFile = func(mygo.OpenDialogOptions) ([]string, error) { return []string{filename}, nil }
	state.Backup.IncludeCourses, state.Backup.IncludeAppearance = true, true
	state.ExportPortableBackup()
	raw, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "sensitive-a") || strings.Contains(string(raw), "internal-a") {
		t.Fatal("private identifiers exported")
	}
	file, err := backup.Decode(raw)
	if err != nil || len(*file.Courses) != 1 {
		t.Fatal("bad file")
	}
	newCourse := backup.Course{Name: "恢复课", Category: "custom", Week: 1, Day: 3, Start: "10:10", End: "10:55"}
	entries := append(*file.Courses, newCourse)
	appearance := "dark"
	newFile := backup.File{Format: backup.Format, Version: 1, Semester: file.Semester, Courses: &entries, Appearance: &appearance}
	filename = filepath.Join(dir, "import.json")
	if err := backup.WriteNewFile(filename, newFile); err != nil {
		t.Fatal(err)
	}
	state.ReadPortableBackup()
	if state.Backup.Added != 1 || state.Backup.Duplicates != 1 {
		t.Fatalf("preview %v", state.Backup)
	}
	if len(state.Snapshot.CustomCourses()) != 1 {
		t.Fatal("preview mutated store")
	}
	state.RestorePortableCourses()
	if len(state.Snapshot.CustomCourses()) != 2 || state.Backup.Added != 0 {
		t.Fatal("restore or idempotence failed")
	}
	state.RestorePortableAppearance()
	if state.ThemeMode != ThemeModeDark {
		t.Fatal("theme not restored")
	}
}
