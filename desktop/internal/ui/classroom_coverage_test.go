package ui

import (
	"fmt"
	"testing"

	"github.com/Glassous/BetterHRBUST/core/academic"
	"github.com/Glassous/BetterHRBUST/core/campus"
	"github.com/Glassous/BetterHRBUST/desktop/internal/app"
	"github.com/egoist/mygo/ui"
)

func TestClassroomCoverageActualEntry(t *testing.T) {
	first := campus.ClassroomDaySchedule{Day: 1, DayVerified: true, Week: 10, BuildingName: "示例楼", Rooms: []academic.ClassroomRoom{
		{ID: "a", Name: "示例A", KnownDays: []int{1}, OccupancyVerified: true, Occupancy: []academic.ClassroomOccupancy{{Day: 1, Start: 1, Span: 2, Type: "course"}}},
		{ID: "b", Name: "示例B", KnownDays: []int{}, OccupancyVerified: false},
	}}
	second := campus.ClassroomDaySchedule{Day: 2, DayVerified: true, Week: 10, BuildingName: "示例楼", Rooms: []academic.ClassroomRoom{{ID: "b", Name: "示例B", KnownDays: []int{2}, OccupancyVerified: true}}}
	third := campus.ClassroomDaySchedule{Day: 3, DayVerified: true, Week: 10, BuildingName: "示例楼", Rooms: []academic.ClassroomRoom{{ID: "a", Name: "示例A", KnownDays: []int{3}, OccupancyVerified: true, Occupancy: []academic.ClassroomOccupancy{{Day: 3, Start: 1, Span: 12, Type: "course"}}}}}
	days := []campus.ClassroomDaySchedule{first, second, third}
	rooms, _ := campus.AggregateClassroomWeekSchedule(days)
	for _, width := range []int{640, 1280} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			s := newFixture(t, true, false)
			s.Classroom.Options = app.LoadState[campus.ClassroomQueryOptions]{Ready: true, Value: campus.ClassroomQueryOptions{Areas: []campus.NamedOption{{ID: "campus", Name: "西区"}}, Weeks: []campus.IntOption{{ID: 10, Name: "第10周"}}}}
			s.Classroom.Buildings = app.LoadState[campus.ClassroomQueryOptions]{Ready: true, Value: campus.ClassroomQueryOptions{Buildings: []campus.NamedOption{{ID: "building", Name: "示例楼"}}}}
			s.Classroom.Schedule = app.LoadState[campus.ClassroomWeekSchedule]{Ready: true, Value: campus.ClassroomWeekSchedule{Week: 10, Days: days, Rooms: rooms, FailedDays: []int{4, 5, 6, 7}}}
			s.Classroom.Day = 0
			s.Navigate("classrooms")
			tt := ui.NewTester(BuildView(s), width, 1080)
			tt.Frame()
			if !tt.HasText("整周无课 0") || !tt.HasText("数据未齐 2") {
				t.Fatal("week summary counted incomplete room as free")
			}
			if !tt.HasText("10 节空") || !tt.HasText("12 节空") {
				t.Fatal("confirmed periods not retained")
			}
			s.Classroom.Day = 1
			tt.Frame()
			if !tt.HasText("整日无课 0") || !tt.HasText("未查完整") {
				t.Fatal("truncated grid marked as free")
			}
			s.Classroom.Day = 2
			tt.Frame()
			if !tt.HasText("整日无课 1") {
				t.Fatal("known empty day is not counted")
			}
			s.Classroom.Day = 0
			tt.Frame()
			if width < 1000 {
				tt.Scroll(float32(width-80), 900, 0, 430)
				tt.Frame()
			}
			clickText(t, tt, "示例A")
			if !s.Classroom.DetailOpen || academic.RoomDayKnown(s.Classroom.Selected, 2) || !tt.HasText("未查") {
				t.Fatal("full-week room detail failed to preserve unknown day")
			}
		})
	}
}
