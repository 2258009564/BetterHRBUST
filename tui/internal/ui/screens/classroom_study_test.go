package screens

import (
	tea "charm.land/bubbletea/v2"
	"encoding/json"
	"github.com/Glassous/BetterHRBUST/core/academic"
	"github.com/Glassous/BetterHRBUST/core/campus"
	"github.com/Glassous/BetterHRBUST/core/model"
	"github.com/Glassous/BetterHRBUST/core/query"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestStudyRecommendationActualClassroomKeys(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "android", "app", "src", "test", "resources", "fixtures", "0043-classroom.week.html"))
	if err != nil {
		t.Fatal(err)
	}
	room := campus.ParseClassroomDaySchedule(string(raw), 1)
	scope := model.MakeAcademicScope("sample", "101", "46", "2")
	enc := func(v any) string { b, _ := json.Marshal(v); return string(b) }
	table := model.Timetable{CompleteGrid: true, VerifiedStudyScope: scope, Cells: []model.TimetableCell{{CourseName: "算法", Day: 1, SectionIndex: 1, Weeks: "1-19周", Location: "西区A310"}}}
	pairs := map[string]string{model.KeySessionFlag: "true", model.KeyProfile: enc(model.Profile{StudentNumber: "sample", InternalID: "101"}),
		model.KeyAcademicTerm:     enc(model.AcademicTermContext{Scope: scope, StartDate: "2026-08-31", ThroughDate: "2027-02-24"}),
		model.KeyTimetableCombine: enc(table), model.KeyTimetableBase: enc(table), model.KeyExams: "[]"}
	deps := wave2TestDeps(t)
	deps.Clock = query.Clock{Today: academic.Date{Year: 2026, Month: 11, Day: 2}, MinuteOfDay: 420, Location: time.FixedZone("HRBUST", 8*3600)}
	deps.Service = query.New(model.NewFromPairs("", pairs), deps.Clock, "test")
	deps.Week = 10
	s := NewClassroom(deps).(*Classroom)
	s.opts = campus.ClassroomQueryOptions{Areas: []campus.NamedOption{{ID: "1", Name: "西区"}}, Buildings: []campus.NamedOption{{ID: "584", Name: "西区一号楼"}}}
	s.sched = campus.ClassroomWeekSchedule{Week: 10, Days: []campus.ClassroomDaySchedule{room}, Rooms: room.Rooms}
	s.SetSize(56, 28)
	press := func(r rune) { s.Update(tea.KeyPressMsg{Code: r, Text: string(r)}) }
	press('s')
	if !strings.Contains(s.View(), "选择具体星期") {
		t.Fatalf("whole week needs explicit day: %s", s.View())
	}
	press('d')
	for _, expected := range []string{"按我的课表找自习室", "2026-11-02", "分钟", "教室开放"} {
		if !strings.Contains(s.View(), expected) {
			t.Fatalf("missing %q", expected)
		}
	}
	press('m')
	press('p')
	if !strings.Contains(s.View(), "最低 60 分钟") || !strings.Contains(s.View(), "预留 25 分钟") {
		t.Fatal("actual controls not applied")
	}
	s.errText = "synthetic failure"
	if !strings.Contains(s.View(), "重查") {
		t.Fatal("stale schedule recommended")
	}
	press('s')
	if s.studyOpen {
		t.Fatal("return to full classroom view failed")
	}
}
