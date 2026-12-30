package academic

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/Glassous/BetterHRBUST/core/model"
)

type officialRow = model.OfficialScheduleRow
type officialChange = model.OfficialScheduleChange

func compactOfficialText(value string) string { return strings.Join(strings.Fields(value), " ") }
func officialRowOf(cell model.TimetableCell) officialRow {
	return officialRow{
		CourseName: compactOfficialText(cell.CourseName), CourseSeq: compactOfficialText(cell.CourseSeq),
		Teacher: compactOfficialText(cell.Teacher), HoursType: compactOfficialText(cell.HoursType),
		Day: cell.Day, SectionIndex: cell.SectionIndex, Weeks: compactOfficialText(cell.Weeks), Location: compactOfficialText(cell.Location),
	}
}
func rowKey(r officialRow) string { b, _ := json.Marshal(r); return string(b) }
func OfficialRows(cells []model.TimetableCell) ([]officialRow, bool) {
	rows := make([]officialRow, 0, len(cells))
	for _, cell := range cells {
		row := officialRowOf(cell)
		if !row.Valid() || cell.IsCustom || cell.IsCancelled || cell.IsMovedOut || cell.IsRescheduled {
			return nil, false
		}
		rows = append(rows, row)
	}
	sort.SliceStable(rows, func(i, j int) bool { return rowKey(rows[i]) < rowKey(rows[j]) })
	return rows, true
}
func sameOfficialRows(a, b []officialRow) bool {
	if len(a) != len(b) {
		return false
	}
	for i, v := range a {
		if v != b[i] {
			return false
		}
	}
	return true
}
func AdvanceOfficialScheduleJournal(old model.OfficialScheduleJournal, scope string, cells []model.TimetableCell) (model.OfficialScheduleJournal, bool) {
	rows, ok := OfficialRows(cells)
	if scope == "" || !ok {
		return old, false
	}
	if !old.Valid() || old.Scope != scope {
		return model.OfficialScheduleJournal{Version: 1, Scope: scope, Reference: rows, Latest: rows, Read: true}, true
	}
	if sameOfficialRows(old.Latest, rows) {
		return old, false
	}
	reference := old.Reference
	if old.Read {
		reference = old.Latest
	}
	return model.OfficialScheduleJournal{Version: 1, Scope: scope, Reference: reference, Latest: rows, Read: false}, true
}

type officialIdentity struct{ name, seq, teacher, hours string }

func identityOf(r officialRow) officialIdentity {
	return officialIdentity{r.CourseName, r.CourseSeq, r.Teacher, r.HoursType}
}

type officialSlot struct{ day, section int }

func slotOf(r officialRow) officialSlot   { return officialSlot{r.Day, r.SectionIndex} }
func ptrRow(row officialRow) *officialRow { return &row }
func pairedOfficialChange(a, b officialRow) officialChange {
	labels := []string{}
	if a.Day != b.Day || a.SectionIndex != b.SectionIndex || a.Weeks != b.Weeks {
		labels = append(labels, "时间调整")
	}
	if a.Location != b.Location {
		labels = append(labels, "教室调整")
	}
	return officialChange{Label: strings.Join(labels, "、"), Before: ptrRow(a), After: ptrRow(b)}
}

// DiffOfficialRows matches exact records by multiplicity, then unambiguously pairs same identity
// in its existing slot. It never guesses between multiple candidate periods or name-only rows.
func DiffOfficialRows(before, after []officialRow) []officialChange {
	oldCounts := map[officialRow]int{}
	for _, row := range before {
		oldCounts[row]++
	}
	fresh := []officialRow{}
	for _, row := range after {
		if oldCounts[row] > 0 {
			oldCounts[row]--
		} else {
			fresh = append(fresh, row)
		}
	}
	prior := []officialRow{}
	for _, row := range before {
		if oldCounts[row] > 0 {
			prior = append(prior, row)
			oldCounts[row]--
		}
	}
	olds, news := map[officialIdentity][]officialRow{}, map[officialIdentity][]officialRow{}
	seen := map[officialIdentity]bool{}
	order := []officialIdentity{}
	add := func(row officialRow, m map[officialIdentity][]officialRow) {
		id := identityOf(row)
		m[id] = append(m[id], row)
		if !seen[id] {
			seen[id] = true
			order = append(order, id)
		}
	}
	for _, r := range prior {
		add(r, olds)
	}
	for _, r := range fresh {
		add(r, news)
	}
	changes := []officialChange{}
	for _, id := range order {
		a, b := olds[id], news[id]
		if id.seq != "" || id.teacher != "" {
			aSlots, bSlots := map[officialSlot][]int{}, map[officialSlot][]int{}
			for i, r := range a {
				aSlots[slotOf(r)] = append(aSlots[slotOf(r)], i)
			}
			for i, r := range b {
				bSlots[slotOf(r)] = append(bSlots[slotOf(r)], i)
			}
			usedA, usedB := make([]bool, len(a)), make([]bool, len(b))
			for i, r := range a {
				aPos, bPos := aSlots[slotOf(r)], bSlots[slotOf(r)]
				if len(aPos) == 1 && len(bPos) == 1 {
					j := bPos[0]
					changes = append(changes, pairedOfficialChange(r, b[j]))
					usedA[i], usedB[j] = true, true
				}
			}
			remainA, remainB := []officialRow{}, []officialRow{}
			for i, r := range a {
				if !usedA[i] {
					remainA = append(remainA, r)
				}
			}
			for i, r := range b {
				if !usedB[i] {
					remainB = append(remainB, r)
				}
			}
			a, b = remainA, remainB
			if len(a) == 1 && len(b) == 1 {
				changes = append(changes, pairedOfficialChange(a[0], b[0]))
				continue
			}
		}
		for _, r := range a {
			changes = append(changes, officialChange{Label: "移出课表", Before: ptrRow(r)})
		}
		for _, r := range b {
			changes = append(changes, officialChange{Label: "新增排课", After: ptrRow(r)})
		}
	}
	return changes
}
func ScheduleRowDescription(r *officialRow) string {
	if r == nil {
		return ""
	}
	location := r.Location
	if location == "" {
		location = "教室待定"
	}
	weeks := r.Weeks
	if weeks == "" {
		weeks = "周次未注明"
	}
	return fmt.Sprintf("%s第%d大节 · %s · %s", classroomWeekdays[r.Day-1], r.SectionIndex, weeks, location)
}
func LocalOfficialScheduleNotes(row *officialRow, moves []model.TimetableRescheduleRecord, cancels []model.CancelledCourseRecord) []string {
	if row == nil || !row.Valid() {
		return nil
	}
	match := func(s model.RescheduleSourceMatch, week int) bool {
		name, seq, teacher, loc := compactOfficialText(s.CourseName), compactOfficialText(s.CourseSeq), compactOfficialText(s.OriginTeacher), compactOfficialText(s.OriginLocation)
		return name == row.CourseName && (seq != "" || teacher != "") && (seq == "" || seq == row.CourseSeq) && (teacher == "" || teacher == row.Teacher) &&
			s.OriginDay == row.Day && s.OriginCombineSection == row.SectionIndex && (loc == "" || loc == row.Location) && IsCourseActiveInWeek(row.Weeks, week)
	}
	notes := []string{}
	for _, r := range moves {
		if !match(r.SourceMatch, r.Week) || r.TargetDay < 1 || r.TargetDay > 7 {
			continue
		}
		period, kind := r.TargetCombineSection, "大节"
		if r.TargetSectionMode == "base" {
			period, kind = r.TargetBaseSection, "小节"
		}
		target := fmt.Sprintf("%s第%d%s", classroomWeekdays[r.TargetDay-1], period, kind)
		if r.TargetWeek > 0 && r.TargetWeek != r.Week {
			target = fmt.Sprintf("第%d周 %s", r.TargetWeek, target)
		}
		if r.Location != "" {
			target += " · " + r.Location
		}
		notes = append(notes, fmt.Sprintf("第%d周已调到%s", r.Week, target))
	}
	for _, r := range cancels {
		if match(r.SourceMatch, r.Week) {
			notes = append(notes, fmt.Sprintf("第%d周已标记为停课", r.Week))
		}
	}
	return notes
}
func OfficialChangesForSnapshot(s *model.Snapshot, date string) (model.OfficialScheduleJournal, []officialChange) {
	journal, ok := s.OfficialScheduleJournalAt(date)
	if !ok {
		return model.OfficialScheduleJournal{}, nil
	}
	changes := DiffOfficialRows(journal.Reference, journal.Latest)
	for i := range changes {
		changes[i].Notes = LocalOfficialScheduleNotes(changes[i].Before, s.ScopedReschedules(journal.Scope), s.ScopedCancelledCourses(journal.Scope))
	}
	return journal, changes
}
