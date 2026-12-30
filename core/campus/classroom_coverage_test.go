package campus

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Glassous/BetterHRBUST/core/academic"
)

// Same 12-column layout as the school's public classroom fixture; every room name is synthetic.
func coverageFixtureDay(day int, rooms ...string) ClassroomDaySchedule {
	labels := []string{"周一", "周二", "周三", "周四", "周五", "周六", "周日"}
	return ParseClassroomDaySchedule(fmt.Sprintf(`<table id="title"><tr><td><div>2026秋西区示例楼 第10周 %s(11-%02d) 教室占用维护</div></td></tr></table><table class="infolist_tab">%s</table>`, labels[day-1], day+1, strings.Join(rooms, "")), day)
}
func coverageFixtureRoom(name string, sections int, busy int) string {
	var head, body strings.Builder
	for i := 1; i <= 12; i++ {
		fmt.Fprintf(&head, "<td>第%d节</td>", i)
	}
	for i := 1; i <= sections; i++ {
		if i <= busy {
			body.WriteString(`<td><font color="#FF0000">●</font></td>`)
		} else {
			body.WriteString(`<td>&nbsp;</td>`)
		}
	}
	return fmt.Sprintf(`<tr><td>%s</td><td>40</td><td>40</td><td>20</td><td>排椅</td><td>普通教室</td><td><table><tr>%s</tr><tr>%s</tr></table></td></tr>`, name, head.String(), body.String())
}

func TestClassroomCoverageMissingRoomAndMissingDay(t *testing.T) {
	first := coverageFixtureDay(1, coverageFixtureRoom("示例A", 12, 2), coverageFixtureRoom("示例B", 8, 0))
	second := coverageFixtureDay(2, coverageFixtureRoom("示例B", 12, 0))
	third := coverageFixtureDay(3, coverageFixtureRoom("示例A", 12, 12))
	days := []ClassroomDaySchedule{first, second, third}
	rooms, _ := AggregateClassroomWeekSchedule(days)
	got := academic.SummarizeClassrooms(rooms, academic.ClassroomScheduleOptions{MinSpan: 1})
	want := map[string]int{"示例A": 10, "示例B": 12}
	for _, r := range got {
		if r.FreeSpan != want[r.Name] {
			t.Errorf("%s: got %d free periods; want %d (only verified complete days)", r.Name, r.FreeSpan, want[r.Name])
		}
	}
	// A complete building page does not prove a room absent that day was empty.
	day2 := academic.SummarizeDayClassrooms(rooms, 2, academic.ClassroomScheduleOptions{})
	for _, r := range day2 {
		if r.Name == "示例A" && r.FreeSpan != 0 {
			t.Errorf("absent room: got %d free periods", r.FreeSpan)
		}
	}
	// An incomplete 8-cell grid isn't an empty 12-cell schedule.
	for _, r := range academic.SummarizeDayClassrooms(first.Rooms, 1, academic.ClassroomScheduleOptions{}) {
		if r.Name == "示例B" && r.FreeSpan != 0 {
			t.Errorf("truncated row: got %d free periods", r.FreeSpan)
		}
	}
}
