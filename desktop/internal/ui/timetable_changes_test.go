package ui

import (
	"testing"
	"time"

	"github.com/Glassous/BetterHRBUST/core/academic"
	"github.com/Glassous/BetterHRBUST/core/model"
	"github.com/Glassous/BetterHRBUST/core/store"
	"github.com/Glassous/BetterHRBUST/desktop/internal/app"
	"github.com/egoist/mygo/ui"
)

func TestOfficialTimetableChangesActualDialog(t *testing.T) {
	s := newFixture(t, true, true)
	profile := s.Snapshot.Profile()
	profile.InternalID = "synthetic-changes"
	date := model.CampusDateString(time.Now())
	scope := model.MakeAcademicScope(profile.StudentNumber, profile.InternalID, "2026", "2")
	original := model.TimetableCell{CourseName: "软件体系结构与设计模式课程实验", CourseSeq: "2", Teacher: "教师甲", Day: 1, SectionIndex: 1, Weeks: "1-16周", Location: "A310"}
	sync := func(cell model.TimetableCell) {
		data := model.Timetable{CompleteGrid: true, VerifiedStudyScope: scope, Cells: []model.TimetableCell{cell}}
		if _, err := s.Writer.Apply(store.Patch{Set: map[string]string{model.KeyProfile: mustJSON(t, profile),
			model.KeyAcademicTerm:     mustJSON(t, model.AcademicTermContext{Scope: scope, StartDate: date, ThroughDate: date}),
			model.KeyTimetableCombine: mustJSON(t, data), model.KeyTimetableBase: mustJSON(t, data)}}); err != nil {
			t.Fatal(err)
		}
		s.ReloadSnapshot()
	}
	sync(original)
	s.Navigate("timetable")
	initial := ui.NewTester(BuildView(s), 1280, 900)
	if initial.HasText("查看变更") {
		t.Fatal("first baseline shows change")
	}
	if _, _, err := s.Writer.UpsertTimetableReschedule(model.TimetableRescheduleRecord{AcademicScope: scope, ID: "local", Week: 3, TargetWeek: 4,
		TargetDay: 3, TargetCombineSection: 2, SourceMatch: model.RescheduleSourceMatch{CourseName: original.CourseName, CourseSeq: "2",
			OriginTeacher: "教师甲", OriginDay: 1, OriginCombineSection: 1, OriginLocation: "A310"}}); err != nil {
		t.Fatal(err)
	}
	moved := original
	moved.Day = 2
	moved.Location = "B407"
	sync(moved)
	for _, size := range [][2]int{{1280, 900}, {640, 760}} {
		for _, mode := range []app.ThemeMode{app.ThemeModeLight, app.ThemeModeDark} {
			s.SetThemeMode(mode)
			s.Timetable.OfficialChangesOpen = false
			tt := ui.NewTester(BuildView(s), size[0], size[1])
			clickText(t, tt, "查看变更")
			if !tt.HasText("原安排") || !tt.HasText("新安排") || !tt.HasText("A310") || !tt.HasText("B407") || !tt.HasText("本地安排") {
				t.Fatal("dialog missing before/after/local warning")
			}
			clickText(t, tt, "标为已读")
			journal, _ := academic.OfficialChangesForSnapshot(s.Snapshot, date)
			if !journal.Read {
				t.Fatal("read toggle did not persist")
			}
			clickText(t, tt, "撤销已读")
			journal, _ = academic.OfficialChangesForSnapshot(s.Snapshot, date)
			if journal.Read {
				t.Fatal("undo did not persist")
			}
			clickText(t, tt, "关闭")
			if len(s.Snapshot.Reschedules()) != 1 {
				t.Fatal("local adjustment changed by reading")
			}
		}
	}
}
