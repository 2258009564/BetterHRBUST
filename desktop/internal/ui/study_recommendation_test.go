package ui

import (
	"fmt"
	"github.com/Glassous/BetterHRBUST/core/academic"
	"github.com/Glassous/BetterHRBUST/core/campus"
	"github.com/Glassous/BetterHRBUST/core/model"
	"github.com/Glassous/BetterHRBUST/core/query"
	"github.com/Glassous/BetterHRBUST/desktop/internal/app"
	"github.com/egoist/mygo/ui"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStudyRecommendationActualClassroomEntry(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "android", "app", "src", "test", "resources", "fixtures", "0043-classroom.week.html"))
	if err != nil {
		t.Fatal(err)
	}
	room := campus.ParseClassroomDaySchedule(string(raw), 1)
	scope := model.MakeAcademicScope("sample", "101", "46", "2")
	timetable := model.Timetable{CompleteGrid: true, VerifiedStudyScope: scope, Cells: []model.TimetableCell{{CourseName: "算法", CourseSeq: "1", Day: 1, SectionIndex: 1, Location: "西区A310", Weeks: "1-19周"}}}
	pairs := map[string]string{model.KeySessionFlag: "true", model.KeyProfile: mustJSON(t, model.Profile{StudentNumber: "sample", InternalID: "101"}),
		model.KeyAcademicTerm:     mustJSON(t, model.AcademicTermContext{Scope: scope, StartDate: "2026-08-31", ThroughDate: "2027-02-24"}),
		model.KeyTimetableCombine: mustJSON(t, timetable), model.KeyTimetableBase: mustJSON(t, timetable), model.KeyExams: "[]"}
	for _, width := range []int{1280, 640} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			s := newFixture(t, true, false)
			s.Snapshot = model.NewFromPairs("", pairs)
			s.Clock = query.Clock{Today: academic.Date{Year: 2026, Month: 11, Day: 2}, MinuteOfDay: 420, Location: time.FixedZone("HRBUST", 8*3600)}
			s.Classroom.Options = app.LoadState[campus.ClassroomQueryOptions]{Ready: true, Value: campus.ClassroomQueryOptions{Areas: []campus.NamedOption{{ID: "1", Name: "西区"}}, Weeks: []campus.IntOption{{ID: 10, Name: "第10周"}}}}
			s.Classroom.Buildings = app.LoadState[campus.ClassroomQueryOptions]{Ready: true, Value: campus.ClassroomQueryOptions{Buildings: []campus.NamedOption{{ID: "584", Name: "西区一号楼"}}}}
			s.Classroom.Schedule = app.LoadState[campus.ClassroomWeekSchedule]{Ready: true, Value: campus.ClassroomWeekSchedule{Week: 10, Days: []campus.ClassroomDaySchedule{room}, Rooms: room.Rooms}}
			s.Classroom.Day = 1
			s.Navigate("classrooms")
			tt := ui.NewTester(BuildView(s), width, 1080)
			tt.Frame()
			if !tt.HasText("按我的课表找自习室") {
				t.Fatal("study entry missing")
			}
			clickText(t, tt, "按我的课表找自习室")
			if !s.Classroom.StudyOpen || !tt.HasText("最低自习时长") {
				t.Fatal("study controls not opened")
			}
			if !tt.HasText("分钟") || !tt.HasText("依据教务排课") {
				t.Fatal("actual study results absent")
			}
			s.Classroom.Schedule.Ready = false
			s.Classroom.Schedule.Error = "synthetic failure"
			tt.Frame()
			if !tt.HasText("重新查询") {
				t.Fatal("stale result not visibly withheld")
			}
		})
	}
}
