package academic

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/Glassous/BetterHRBUST/core/model"
)

func sampleOfficialCell() model.TimetableCell {
	return model.TimetableCell{CourseName: "算法", CourseSeq: "2", Teacher: "教师甲", HoursType: "讲课", Day: 1, SectionIndex: 1, Weeks: "1-16周", Location: "A310"}
}
func TestOfficialSharedFixtures(t *testing.T) {
	var fixture struct {
		Cases []struct {
			Name          string
			Before, After []model.TimetableCell
			Expected      []model.OfficialScheduleChange
		}
	}
	b, err := os.ReadFile("../../shared/testdata/official-schedule-changes.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(b, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, v := range fixture.Cases {
		t.Run(v.Name, func(t *testing.T) {
			j, _ := AdvanceOfficialScheduleJournal(model.OfficialScheduleJournal{}, "A", v.Before)
			j, _ = AdvanceOfficialScheduleJournal(j, "A", v.After)
			got := DiffOfficialRows(j.Reference, j.Latest)
			if !reflect.DeepEqual(got, v.Expected) {
				a, _ := json.Marshal(got)
				b, _ := json.Marshal(v.Expected)
				t.Fatalf("got %s want %s", a, b)
			}
		})
	}
}
func TestOfficialJournalScopeAndUnread(t *testing.T) {
	a := sampleOfficialCell()
	j, _ := AdvanceOfficialScheduleJournal(model.OfficialScheduleJournal{}, "A", []model.TimetableCell{a})
	if !j.Read || len(DiffOfficialRows(j.Reference, j.Latest)) != 0 {
		t.Fatal("initial sync must not notify")
	}
	b := a
	b.Day = 2
	j, _ = AdvanceOfficialScheduleJournal(j, "A", []model.TimetableCell{b})
	c := b
	c.Day = 3
	c.Location = "B101"
	j, _ = AdvanceOfficialScheduleJournal(j, "A", []model.TimetableCell{c})
	diff := DiffOfficialRows(j.Reference, j.Latest)
	if len(diff) != 1 || diff[0].Before.Day != 1 || diff[0].After.Day != 3 || j.Read {
		t.Fatal("unread cumulative")
	}
	if next, changed := AdvanceOfficialScheduleJournal(j, "A", []model.TimetableCell{{CourseName: "bad", Day: 8}}); changed || !reflect.DeepEqual(next, j) {
		t.Fatal("invalid data changes journal")
	}
	j.Read = true
	next, changed := AdvanceOfficialScheduleJournal(j, "A", []model.TimetableCell{c})
	if changed || !next.Read {
		t.Fatal("repeat sync changed acknowledgement")
	}
	d := c
	d.Day = 4
	j, _ = AdvanceOfficialScheduleJournal(j, "A", []model.TimetableCell{d})
	if DiffOfficialRows(j.Reference, j.Latest)[0].Before.Day != 3 {
		t.Fatal("read baseline not advanced")
	}
	for _, scope := range []string{"B", "A-next-term"} {
		reset, _ := AdvanceOfficialScheduleJournal(j, scope, []model.TimetableCell{a})
		if !reset.Read || len(DiffOfficialRows(reset.Reference, reset.Latest)) > 0 {
			t.Fatal("first sync scope false notification")
		}
	}
}
func TestOfficialLocalNotesDoNotConfuseOtherCourses(t *testing.T) {
	cell := sampleOfficialCell()
	cell.Weeks = "1-16周(单)"
	row := officialRowOf(cell)
	source := model.RescheduleSourceMatch{CourseName: "算法", CourseSeq: "2", OriginTeacher: "教师甲", OriginDay: 1, OriginCombineSection: 1, OriginLocation: "A310"}
	rec := model.TimetableRescheduleRecord{Week: 3, TargetWeek: 4, TargetDay: 2, TargetCombineSection: 3, SourceMatch: source}
	wrong := rec
	wrong.SourceMatch.CourseSeq = "9"
	even := rec
	even.Week = 2
	moves := []model.TimetableRescheduleRecord{rec, wrong, even}
	notes := LocalOfficialScheduleNotes(&row, moves, []model.CancelledCourseRecord{{Week: 3, SourceMatch: source}})
	if len(notes) != 2 || !reflect.DeepEqual(moves[0], rec) {
		t.Fatalf("unexpected notes: %v", notes)
	}
}
