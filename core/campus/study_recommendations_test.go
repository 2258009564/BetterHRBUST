package campus

import (
	"encoding/json"
	"github.com/Glassous/BetterHRBUST/core/academic"
	"github.com/Glassous/BetterHRBUST/core/model"
	"strings"
	"testing"
	"time"
)

func TestStudyActualClassroomParserAndVerifiedDay(t *testing.T) {
	raw := loadAndroidFixture(t, "0043-classroom.week.html")
	parsed := ParseClassroomDaySchedule(raw, 1)
	if !parsed.DayVerified || len(parsed.Rooms) == 0 || !parsed.Rooms[0].OccupancyVerified {
		t.Fatalf("actual grid not verified: %+v", parsed)
	}
	enc := func(v any) string { b, _ := json.Marshal(v); return string(b) }
	scope := model.MakeAcademicScope("sample", "101", "46", "2")
	table := model.Timetable{CompleteGrid: true, VerifiedStudyScope: scope, Cells: []model.TimetableCell{{ID: "x", CourseName: "课程", CourseSeq: "1", Day: 1, SectionIndex: 1, Weeks: "1-19周", Location: "西区A201"}}}
	s := model.NewFromPairs("", map[string]string{model.KeySessionFlag: "true", model.KeyProfile: enc(map[string]any{"studentNumber": "sample", "internalId": "101"}),
		model.KeyAcademicTerm:     enc(model.AcademicTermContext{Scope: scope, CalendarLabel: "2026 秋", StartDate: "2026-08-31", ThroughDate: "2027-02-24"}),
		model.KeyTimetableCombine: enc(table), model.KeyTimetableBase: enc(table), model.KeyExams: "[]"})
	now := time.Date(2026, 11, 1, 23, 0, 0, 0, time.UTC) // 11/2 07:00 school time
	schedule := ClassroomWeekSchedule{Days: []ClassroomDaySchedule{parsed}, Week: 10, BuildingName: parsed.BuildingName}
	opts := academic.StudyOptions{Buffer: 15, MinMinutes: 45}
	result := RecommendStudyRooms(s, schedule, "西区", "西区一号楼", 10, 1, now, opts)
	if !result.Ready || len(result.Recommendations) == 0 || result.Date != "2026-11-02" {
		t.Fatalf("got %+v", result)
	}
	bad := parsed
	bad.DayVerified = false
	for _, check := range []ClassroomDaySchedule{bad, func() ClassroomDaySchedule { v := parsed; v.Date = "11-03"; return v }(), func() ClassroomDaySchedule { v := parsed; v.BuildingName = "南区"; return v }()} {
		schedule.Days = []ClassroomDaySchedule{check}
		if got := RecommendStudyRooms(s, schedule, "西区", "西区一号楼", 10, 1, now, opts); got.Ready || len(got.Recommendations) != 0 {
			t.Fatalf("mismatched day recommended: %+v", got)
		}
	}
	missing := ParseClassroomDaySchedule(strings.Replace(raw, "周一(11-02)", "", 1), 1)
	if missing.DayVerified {
		t.Fatal("guessed day labeled verified")
	}
}
