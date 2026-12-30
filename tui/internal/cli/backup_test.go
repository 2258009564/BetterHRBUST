package cli

import (
	"encoding/json"
	"github.com/Glassous/BetterHRBUST/core/backup"
	"github.com/Glassous/BetterHRBUST/core/model"
	"github.com/Glassous/BetterHRBUST/core/store"
	"path/filepath"
	"testing"
	"time"
)

func TestBackupCLIActualExportPreviewConfirmRestore(t *testing.T) {
	dir := t.TempDir()
	w := store.NewWriter(dir)
	scope := model.MakeAcademicScope("sensitive-a", "internal-a", "46", "2")
	date := model.CampusDateString(time.Now())
	table := model.Timetable{CompleteGrid: true, VerifiedStudyScope: scope}
	enc := func(v any) string { raw, _ := json.Marshal(v); return string(raw) }
	if _, err := w.Apply(store.Patch{Set: map[string]string{model.KeyProfile: enc(model.Profile{StudentNumber: "sensitive-a", InternalID: "internal-a"}),
		model.KeyAcademicTerm:     enc(model.AcademicTermContext{Scope: scope, StartDate: date, ThroughDate: date}),
		model.KeyTimetableCombine: enc(table), model.KeyTimetableBase: enc(table)}}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := w.UpsertCustomCourse(model.CustomCourseRecord{AcademicScope: scope, CourseName: "课程", Category: "lab", Day: 1, Week: 1, SlotType: "combine", SlotPeriod: 1}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "backup.json")
	run := func(args ...string) (map[string]any, int) {
		argv := append([]string{"backup"}, args...)
		argv = append(argv, "--file", path, "--data-dir", dir, "--config", filepath.Join(dir, "config.json"), "--json")
		out, _, code := captureRun(t, ModeCLI, argv...)
		var response map[string]any
		if err := json.Unmarshal([]byte(out), &response); err != nil {
			t.Fatalf("%s (%v)", out, err)
		}
		return response, code
	}
	if _, code := run("export", "--courses", "--appearance"); code != 0 {
		t.Fatal("export failed")
	}
	file, err := backup.ReadFile(path)
	if err != nil || len(*file.Courses) != 1 {
		t.Fatal("bad export")
	}
	path = filepath.Join(dir, "restore.json")
	extra := backup.Course{Name: "恢复课", Category: "custom", Week: 1, Day: 3, Start: "10:10", End: "10:55"}
	rows := append(*file.Courses, extra)
	file.Courses = &rows
	if err := backup.WriteNewFile(path, file); err != nil {
		t.Fatal(err)
	}
	if response, code := run("preview"); code != 0 || response["add"] != float64(1) || response["duplicates"] != float64(1) {
		t.Fatalf("bad preview %v", response)
	}
	if _, code := run("restore", "--courses"); code == 0 {
		t.Fatal("unconfirmed restore accepted")
	}
	if response, code := run("restore", "--courses", "--yes"); code != 0 || response["added"] != float64(1) {
		t.Fatalf("restore %v", response)
	}
	if response, code := run("restore", "--courses", "--yes"); code != 0 || response["added"] != float64(0) {
		t.Fatalf("reimport %v", response)
	}
	if _, code := run("restore", "--appearance", "--yes"); code != 0 {
		t.Fatal("appearance restore failed")
	}
}
