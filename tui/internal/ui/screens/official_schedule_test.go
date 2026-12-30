package screens

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/Glassous/BetterHRBUST/core/academic"
	"github.com/Glassous/BetterHRBUST/core/model"
	"github.com/Glassous/BetterHRBUST/core/query"
	"github.com/Glassous/BetterHRBUST/core/store"
	"github.com/Glassous/BetterHRBUST/tui/internal/ui"
)

func TestOfficialScheduleChangesRealKeys(t *testing.T) {
	deps := wave2TestDeps(t)
	dir := t.TempDir()
	w := store.NewWriter(dir)
	day := model.CampusDateString(time.Now())
	scope := model.MakeAcademicScope("synthetic", "1", "2026", "2")
	encode := func(v any) string { b, _ := json.Marshal(v); return string(b) }
	row := model.TimetableCell{CourseName: "算法", CourseSeq: "2", Teacher: "教师甲", Day: 1, SectionIndex: 1, Weeks: "1-16周", Location: "A310"}
	sync := func(r model.TimetableCell) {
		table := model.Timetable{CompleteGrid: true, VerifiedStudyScope: scope, Cells: []model.TimetableCell{r}}
		if _, err := w.Apply(store.Patch{Set: map[string]string{model.KeyProfile: encode(model.Profile{StudentNumber: "synthetic", InternalID: "1"}),
			model.KeyAcademicTerm:     encode(model.AcademicTermContext{Scope: scope, StartDate: day, ThroughDate: day}),
			model.KeyTimetableCombine: encode(table), model.KeyTimetableBase: encode(table)}}); err != nil {
			t.Fatal(err)
		}
	}
	sync(row)
	row.Location = "B407"
	sync(row)
	deps.Reload = func(old ui.Deps) ui.Deps {
		raw, _ := w.ReadKeys()
		old.Service = query.New(model.NewFromPairs(dir, raw), old.Clock, "test")
		return old
	}
	deps = deps.Reload(deps)
	screen := NewTimetable(deps)
	screen.SetSize(100, 28)
	screen, _ = screen.Update(screen.Init()())
	screen, _ = screen.Update(tea.KeyPressMsg{Code: 'g', Text: "g"})
	for _, want := range []string{"教务课表变更", "原安排", "新安排", "A310", "B407", "未读"} {
		if !strings.Contains(screen.View(), want) {
			t.Fatalf("missing %q", want)
		}
	}
	read := func(wanted bool) {
		_, cmd := screen.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		if cmd == nil {
			t.Fatal("no read action")
		}
		var load tea.Cmd
		screen, load = screen.Update(cmd())
		if load == nil {
			t.Fatal("no reload")
		}
		screen, _ = screen.Update(load())
		raw, _ := w.ReadKeys()
		j, _ := academic.OfficialChangesForSnapshot(model.NewFromPairs(dir, raw), day)
		if j.Read != wanted {
			t.Fatal("read state failed")
		}
	}
	read(true)
	read(false)
	screen.SetSize(56, 20)
	if !strings.Contains(screen.View(), "B407") {
		t.Fatal("narrow screen hides new location")
	}
	screen, _ = screen.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if strings.Contains(screen.View(), "原安排：") {
		t.Fatal("escape did not return")
	}
}
