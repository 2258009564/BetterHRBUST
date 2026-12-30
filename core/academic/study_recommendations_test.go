package academic

import (
	"encoding/json"
	"github.com/Glassous/BetterHRBUST/core/model"
	"os"
	"reflect"
	"testing"
)

func TestStudyWindowsShared(t *testing.T) {
	raw, err := os.ReadFile("../../shared/testdata/study-windows.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Cases []struct {
			Name        string
			RoomWindows []StudyInterval
			Busy        []StudyBusy
			Options     StudyOptions
			Expected    []StudyWindow
		}
	}
	if err = json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, item := range fixture.Cases {
		t.Run(item.Name, func(t *testing.T) {
			got := StudyWindows(item.RoomWindows, item.Busy, item.Options)
			if !reflect.DeepEqual(got, item.Expected) {
				t.Fatalf("got %+v want %+v", got, item.Expected)
			}
		})
	}
}
func TestStudyRoomWindowsAndKinds(t *testing.T) {
	room := ClassroomRoom{ID: "1", Name: "西1-301", RoomType: "多媒体教室", ScheduleCapacity: 40, OccupancyVerified: true,
		Occupancy: []ClassroomOccupancy{{Day: 1, Start: 2, Span: 1}}}
	expected := []StudyInterval{{490, 535}, {610, 710}, {810, 1030}, {1080, 1290}}
	if got := ClassroomStudyWindows(room, 1); !reflect.DeepEqual(got, expected) {
		t.Fatalf("got %+v", got)
	}
	bad := room
	bad.OccupancyVerified = false
	if len(ClassroomStudyWindows(bad, 1)) != 0 {
		t.Fatal("unverified room")
	}
	bad = room
	bad.RoomType = "建筑设计教室"
	if StudyableRoom(bad) {
		t.Fatal("design room")
	}
	bad = room
	bad.ScheduleCapacity = 0
	if StudyableRoom(bad) {
		t.Fatal("no capacity")
	}
	if !StudyCampusMismatch("西区", "南区教学楼") || StudyCampusMismatch("西区", "A301") {
		t.Fatal("campus warning fabricated")
	}
}
func TestStudyPersonalExactCustomMoveAndExam(t *testing.T) {
	scope := "scope"
	enc := func(v any) string { b, _ := json.Marshal(v); return string(b) }
	raw := model.Timetable{Cells: []model.TimetableCell{
		{ID: "a", CourseName: "算法", CourseSeq: "1", Teacher: "教师", Day: 1, SectionIndex: 1, Location: "A310", Weeks: "1-19周"},
		{ID: "b", CourseName: "另一个课", CourseSeq: "2", Teacher: "教师", Day: 1, SectionIndex: 3, Location: "A201", Weeks: "1-19周"},
	}}
	reschedule := model.TimetableRescheduleRecord{ID: "move", AcademicScope: scope, Week: 10, TargetWeek: 10,
		SourceMatch: model.RescheduleSourceMatch{CourseName: "算法", CourseSeq: "1", OriginTeacher: "教师", OriginDay: 1, OriginCombineSection: 1, OriginBaseSections: []int{1}, OriginLocation: "A310"},
		TargetDay:   1, TargetSectionMode: "combine", TargetCombineSection: 3, TargetBaseSection: 5, Location: "B407"}
	custom := model.CustomCourseRecord{ID: "lab", AcademicScope: scope, CourseName: "独立实验", Week: 10, Day: 1, TimeMode: "custom", StartTime: "16:00", EndTime: "16:40"}
	cancelled := model.CancelledCourseRecord{ID: "stop", AcademicScope: scope, Week: 10, SourceMatch: model.RescheduleSourceMatch{CourseName: "另一个课", CourseSeq: "2", OriginTeacher: "教师", OriginDay: 1, OriginBaseSections: []int{3}, OriginCombineSection: 2, OriginLocation: "A201"}}
	source := map[string]string{model.KeyTimetableBase: enc(raw), model.KeyTimetableReschedules: enc([]model.TimetableRescheduleRecord{reschedule}),
		model.KeyTimetableCancelled: enc([]model.CancelledCourseRecord{cancelled}), model.KeyTimetableCustom: enc([]model.CustomCourseRecord{custom}),
		model.KeyExams: enc([]model.ExamRecord{{CourseName: "考试", Time: "2026-11-02 18:10-19:00"}, {CourseName: "待确认", Time: "2026-11-02"}})}
	snap := model.NewFromPairs("", source)
	got, unknown := PersonalStudyBusy(snap, scope, 10, 1, Date{2026, 11, 2})
	if !unknown || len(got) != 3 {
		t.Fatalf("got %+v uncertain %v", got, unknown)
	}
	byName := map[string]StudyInterval{}
	for _, item := range got {
		byName[item.Name] = item.StudyInterval
	}
	if !reflect.DeepEqual(byName, map[string]StudyInterval{"算法": {810, 910}, "独立实验": {960, 1000}, "考试": {1090, 1140}}) {
		t.Fatalf("got %+v", byName)
	}
}

func TestStudyWeakLocalSourceCannotPromiseFreeTime(t *testing.T) {
	c := model.TimetableCell{CourseName: "同名课程", CourseSeq: "1", Teacher: "教师甲", Day: 1, SectionIndex: 1, Location: "A310"}
	weak := model.RescheduleSourceMatch{CourseName: "同名课程", OriginDay: 1, OriginCombineSection: 1}
	if exactStudyBaseSource(c, weak) {
		t.Fatal("weak source removed actual commitment")
	}
	strong := weak
	strong.CourseSeq = "2"
	if exactStudyBaseSource(c, strong) {
		t.Fatal("different course sequence removed")
	}
	strong.CourseSeq = "1"
	strong.OriginTeacher = "教师乙"
	if exactStudyBaseSource(c, strong) {
		t.Fatal("different teacher removed")
	}
	strong.OriginTeacher = "教师甲"
	if !exactStudyBaseSource(c, strong) {
		t.Fatal("exact source not identified")
	}
}
