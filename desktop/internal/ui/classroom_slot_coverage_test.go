package ui

import (
	"github.com/Glassous/BetterHRBUST/core/academic"
	"github.com/Glassous/BetterHRBUST/core/campus"
	"github.com/Glassous/BetterHRBUST/desktop/internal/app"
	"testing"
)

func TestRoomSlotDetailRejectsPartialMatrix(t *testing.T) {
	room := academic.ClassroomRoom{ID: "partial", Name: "示例乙", KnownDays: []int{}}
	state := &app.ClassroomState{Selected: room, Day: 2}
	state.Schedule.Value.Days = []campus.ClassroomDaySchedule{{Day: 2, Rooms: []academic.ClassroomRoom{room}}}
	slots, known, _ := classroomSlotDayLines(state, 1)
	if slots != 0 || known != 0 {
		t.Fatal("a returned room with a truncated grid was reported as confirmed")
	}
}
