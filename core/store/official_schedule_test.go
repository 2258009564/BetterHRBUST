package store

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Glassous/BetterHRBUST/core/academic"
	"github.com/Glassous/BetterHRBUST/core/model"
)

func TestOfficialScheduleAtomicReadAndSync(t *testing.T) {
	w := NewWriter(t.TempDir())
	day := model.CampusDateString(time.Now())
	scope := model.MakeAcademicScope("A", "1", "2026", "2")
	encode := func(v any) string { b, _ := json.Marshal(v); return string(b) }
	row := model.TimetableCell{CourseName: "算法", CourseSeq: "2", Teacher: "教师甲", Day: 1, SectionIndex: 1, Weeks: "1-16周", Location: "A310"}
	sync := func(scope, account, id string, cell model.TimetableCell, complete bool) {
		table := model.Timetable{CompleteGrid: complete, Cells: []model.TimetableCell{cell}}
		if complete {
			table.VerifiedStudyScope = scope
		}
		if _, err := w.Apply(Patch{Set: map[string]string{model.KeyProfile: encode(model.Profile{StudentNumber: account, InternalID: id}),
			model.KeyAcademicTerm:     encode(model.AcademicTermContext{Scope: scope, StartDate: day, ThroughDate: day}),
			model.KeyTimetableCombine: encode(table), model.KeyTimetableBase: encode(table)}}); err != nil {
			t.Fatal(err)
		}
	}
	read := func() (model.OfficialScheduleJournal, []model.OfficialScheduleChange) {
		raw, err := w.ReadKeys()
		if err != nil {
			t.Fatal(err)
		}
		return academic.OfficialChangesForSnapshot(model.NewFromPairs(w.dir, raw), day)
	}
	sync(scope, "A", "1", row, true)
	j, c := read()
	if !j.Read || len(c) != 0 {
		t.Fatal("first sync")
	}
	moved := row
	moved.Day = 2
	sync(scope, "A", "1", moved, false)
	_, c = read()
	if len(c) != 0 {
		t.Fatal("incomplete response notified")
	}
	sync(scope, "A", "1", moved, true)
	j, c = read()
	if j.Read || len(c) != 1 {
		t.Fatal("verified changes missing")
	}
	oldRevision := j.Revision()
	if _, err := w.SetOfficialScheduleRead(scope, oldRevision, true); err != nil {
		t.Fatal(err)
	}
	j, _ = read()
	if !j.Read {
		t.Fatal("acknowledgement not persisted")
	}
	if _, err := w.SetOfficialScheduleRead(scope, oldRevision, false); err != nil {
		t.Fatal(err)
	}
	j, _ = read()
	if j.Read {
		t.Fatal("undo not persisted")
	}
	newer := moved
	newer.Day = 3
	sync(scope, "A", "1", newer, true)
	if _, err := w.SetOfficialScheduleRead(scope, oldRevision, true); err == nil {
		t.Fatal("old UI acknowledged unseen change")
	}
	j, c = read()
	if j.Read || c[0].After.Day != 3 || c[0].Before.Day != 1 {
		t.Fatal("unread history lost")
	}
	b := model.MakeAcademicScope("B", "2", "2026", "2")
	sync(b, "B", "2", row, true)
	j, c = read()
	if j.Scope != b || !j.Read || len(c) > 0 {
		t.Fatal("cross-account false change")
	}
}
