package app

import (
	"github.com/Glassous/BetterHRBUST/core/academic"
	"github.com/Glassous/BetterHRBUST/core/campus"
	"github.com/Glassous/BetterHRBUST/core/model"
	"path/filepath"
	"testing"
)

func TestRestoreClassroomCoverageDoesNotTrustLegacyEmptyRoomCache(t *testing.T) {
	dir := t.TempDir()
	opts := Options{DataDir: filepath.Join(dir, "data"), ConfigPath: filepath.Join(dir, "config.json")}
	s := New(opts)
	options := campus.ClassroomQueryOptions{Areas: []campus.NamedOption{{ID: "A", Name: "校园"}}, Weeks: []campus.IntOption{{ID: 10, Name: "第10周"}}}
	buildings := campus.ClassroomQueryOptions{Buildings: []campus.NamedOption{{ID: "B", Name: "示例楼"}}}
	s.persistCache(model.KeyCacheClassroomOptions, options)
	s.persistCache(model.KeyCacheClassroomBuildings, classroomBuildingsCache{AreaID: "A", Options: buildings})
	old := academic.ClassroomRoom{Name: "旧教室"}
	verified := academic.ClassroomRoom{Name: "完整教室", OccupancyVerified: true}
	raw := campus.ClassroomWeekSchedule{Week: 10, BuildingName: "示例楼", Days: []campus.ClassroomDaySchedule{
		{Day: 1, Week: 10, BuildingName: "示例楼", DayVerified: true, Rooms: []academic.ClassroomRoom{old, verified}},
		{Day: 2, Week: 10, BuildingName: "其它楼", DayVerified: true, Rooms: []academic.ClassroomRoom{verified}},
	}, Rooms: []academic.ClassroomRoom{old, verified, {Name: "仅旧汇总"}}}
	s.persistCache(model.KeyCacheClassroomSchedule, classroomScheduleCache{AreaID: "A", BuildingID: "B", Week: 10, Schedule: raw})
	reopened := New(opts).Classroom.Schedule
	if !reopened.Ready || !reopened.Stale {
		t.Fatal("offline classroom cache unavailable")
	}
	want := map[string]int{"旧教室": 0, "完整教室": 12, "仅旧汇总": 0}
	for _, summary := range reopened.Value.Summaries {
		if summary.FreeSpan != want[summary.Name] {
			t.Errorf("legacy room %s got %d free periods, expected %d", summary.Name, summary.FreeSpan, want[summary.Name])
		}
	}
	for _, room := range reopened.Value.Rooms {
		if academic.RoomDayKnown(room, 2) {
			t.Errorf("wrong building restored as known: %s", room.Name)
		}
	}
	s.persistCache(model.KeyCacheClassroomSchedule, classroomScheduleCache{AreaID: "other-campus", BuildingID: "B", Week: 10, Schedule: raw})
	if New(opts).Classroom.Schedule.Ready {
		t.Fatal("same building id from another campus restored")
	}
}

func TestClassroomScopeSwitchNeverReusesOldOfflineGrid(t *testing.T) {
	dir := t.TempDir()
	s := New(Options{DataDir: dir, ConfigPath: filepath.Join(dir, "config.json"), RunAsync: func(f func()) { f() }})
	cs := &s.Classroom
	cs.Options = LoadState[campus.ClassroomQueryOptions]{Ready: true, Value: campus.ClassroomQueryOptions{Areas: []campus.NamedOption{{ID: "A", Name: "西区"}}, Weeks: []campus.IntOption{{ID: 10, Name: "第10周"}, {ID: 11, Name: "第11周"}}}}
	cs.Buildings = LoadState[campus.ClassroomQueryOptions]{Ready: true, Value: campus.ClassroomQueryOptions{Buildings: []campus.NamedOption{{ID: "B1", Name: "示例楼"}, {ID: "B2", Name: "另一个楼"}}}}
	cs.Schedule = LoadState[campus.ClassroomWeekSchedule]{Ready: true, Stale: true, Value: campus.ClassroomWeekSchedule{Week: 10, BuildingName: "示例楼", Rooms: []academic.ClassroomRoom{{Name: "旧楼教室", KnownDays: []int{1}}}}}
	cs.scheduleArea, cs.scheduleBuilding, cs.scheduleWeek = "A", "B1", 10
	// Same scope: a failed refresh may retain the clearly marked offline snapshot.
	s.FetchClassroomWeek()
	if !cs.Schedule.Ready || !cs.Schedule.Stale || cs.Schedule.Error == "" {
		t.Fatal("same-scope offline cache lost")
	}
	cs.Building = 1
	cs.DetailOpen = true
	s.FetchClassroomWeek()
	if cs.Schedule.Ready || cs.Schedule.Stale || cs.DetailOpen || len(cs.Schedule.Value.Rooms) != 0 || cs.Schedule.Error == "" {
		t.Fatal("old room grid survived a new building query failure")
	}
}
