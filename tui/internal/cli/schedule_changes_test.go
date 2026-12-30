package cli

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/Glassous/BetterHRBUST/core/model"
	"github.com/Glassous/BetterHRBUST/core/store"
)

func TestOfficialScheduleCLIReadUndo(t *testing.T) {
	dir := t.TempDir()
	w := store.NewWriter(dir)
	date := model.CampusDateString(time.Now())
	scope := model.MakeAcademicScope("fixture", "1", "2026", "2")
	encode := func(v any) string { b, _ := json.Marshal(v); return string(b) }
	row := model.TimetableCell{CourseName: "算法", CourseSeq: "2", Teacher: "教师甲", Day: 1, SectionIndex: 1, Weeks: "1-16周", Location: "A310"}
	sync := func() {
		table := model.Timetable{CompleteGrid: true, VerifiedStudyScope: scope, Cells: []model.TimetableCell{row}}
		if _, err := w.Apply(store.Patch{Set: map[string]string{model.KeySessionFlag: "true", model.KeyProfile: encode(model.Profile{StudentNumber: "fixture", InternalID: "1"}),
			model.KeyAcademicTerm:     encode(model.AcademicTermContext{Scope: scope, StartDate: date, ThroughDate: date}),
			model.KeyTimetableCombine: encode(table), model.KeyTimetableBase: encode(table)}}); err != nil {
			t.Fatal(err)
		}
	}
	sync()
	row.Location = "B407"
	sync()
	out, errOut, code := captureRun(t, ModeCLI, "schedule-changes", "--data-dir", dir)
	if code != 0 || !strings.Contains(out, "原安排") || !strings.Contains(out, "A310") || !strings.Contains(out, "B407") {
		t.Fatalf("code=%d out=%s err=%s", code, out, errOut)
	}
	out, _, code = captureRun(t, ModeCLI, "schedule-changes", "--data-dir", dir, "--mark-read", "--json")
	if code != 0 || !strings.Contains(out, `"read": true`) {
		t.Fatalf("mark: %d %s", code, out)
	}
	out, _, code = captureRun(t, ModeCLI, "schedule-changes", "--data-dir", dir, "--undo-read", "--json")
	if code != 0 || !strings.Contains(out, `"read": false`) {
		t.Fatalf("undo: %d %s", code, out)
	}
}
