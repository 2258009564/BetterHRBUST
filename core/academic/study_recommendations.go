package academic

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Glassous/BetterHRBUST/core/model"
)

// Study intervals are minute offsets on the school's local day, [start,end).
type StudyInterval struct {
	Start int `json:"start"`
	End   int `json:"end"`
}
type StudyBusy struct {
	StudyInterval
	Name     string `json:"name,omitempty"`
	Location string `json:"location,omitempty"`
	Exam     bool   `json:"exam,omitempty"`
}
type StudyWindow struct {
	StudyInterval
	Duration int `json:"duration"`
}
type StudyOptions struct {
	Buffer     int `json:"buffer"`
	MinMinutes int `json:"minMinutes"`
	NotBefore  int `json:"notBefore"`
}
type StudyRecommendation struct {
	StudyWindow
	RoomID   string     `json:"roomId"`
	RoomName string     `json:"roomName"`
	Seats    int        `json:"seats"`
	Previous *StudyBusy `json:"previous,omitempty"`
	Next     *StudyBusy `json:"next,omitempty"`
}

func validStudyInterval(v StudyInterval) bool {
	return v.Start >= 0 && v.End <= 24*60 && v.End > v.Start
}

// StudyWindows subtracts buffered personal commitments from verified room windows.
func StudyWindows(roomWindows []StudyInterval, busy []StudyBusy, opts StudyOptions) []StudyWindow {
	sorted := make([]StudyBusy, 0, len(busy))
	for _, b := range busy {
		if validStudyInterval(b.StudyInterval) {
			sorted = append(sorted, b)
		}
	}
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Start < sorted[j].Start })
	out := make([]StudyWindow, 0)
	buffer := min(120, max(0, opts.Buffer))
	minimum := max(1, opts.MinMinutes)
	for _, w := range roomWindows {
		if !validStudyInterval(w) {
			continue
		}
		cursor := max(w.Start, opts.NotBefore)
		for _, b := range sorted {
			start, end := b.Start-buffer, b.End+buffer
			if end <= cursor {
				continue
			}
			if start >= w.End {
				break
			}
			if start-cursor >= minimum {
				out = append(out, StudyWindow{StudyInterval{cursor, start}, start - cursor})
			}
			cursor = max(cursor, end)
			if cursor >= w.End {
				break
			}
		}
		if w.End-cursor >= minimum {
			out = append(out, StudyWindow{StudyInterval{cursor, w.End}, w.End - cursor})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Start != out[j].Start {
			return out[i].Start < out[j].Start
		}
		return out[i].Duration > out[j].Duration
	})
	return out
}
func StudyableRoom(room ClassroomRoom) bool {
	if !room.OccupancyVerified || room.ScheduleCapacity <= 0 ||
		(!strings.Contains(room.RoomType, "教室") && !strings.Contains(room.RoomType, "自习室")) {
		return false
	}
	for _, excluded := range []string{"实验", "机房", "专用", "研究", "设计"} {
		if strings.Contains(room.RoomType, excluded) {
			return false
		}
	}
	return true
}

// ClassroomStudyWindows preserves the actual lesson clock and never bridges lunch/dinner merely because two slots are empty.
func ClassroomStudyWindows(room ClassroomRoom, day int) []StudyInterval {
	if !StudyableRoom(room) || day < 1 || day > 7 {
		return nil
	}
	var out []StudyInterval
	occupied := ExpandClassroomOccupancy(room.Occupancy)
	previous := 0
	for i, raw := range BaseSlots {
		period := i + 1
		if occupied[OccupancyKey(day, period)] {
			continue
		}
		start, end, ok := parseSlotMinutes(raw)
		if !ok {
			continue
		}
		if len(out) > 0 && period == previous+1 && start-out[len(out)-1].End <= 20 {
			out[len(out)-1].End = end
		} else {
			out = append(out, StudyInterval{start, end})
		}
		previous = period
	}
	return out
}
func RankStudyRooms(rooms []ClassroomRoom, day int, busy []StudyBusy, opts StudyOptions) []StudyRecommendation {
	result := make([]StudyRecommendation, 0)
	for _, room := range rooms {
		slots := StudyWindows(ClassroomStudyWindows(room, day), busy, opts)
		if len(slots) == 0 {
			continue
		}
		best := slots[0]
		id := room.ID
		if id == "" {
			id = room.Name
		}
		recommendation := StudyRecommendation{StudyWindow: best, RoomID: id, RoomName: room.Name, Seats: room.Seats}
		for _, b := range busy {
			if b.End <= best.Start && (recommendation.Previous == nil || b.End > recommendation.Previous.End) {
				copy := b
				recommendation.Previous = &copy
			}
			if b.Start >= best.End && (recommendation.Next == nil || b.Start < recommendation.Next.Start) {
				copy := b
				recommendation.Next = &copy
			}
		}
		result = append(result, recommendation)
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Start != result[j].Start {
			return result[i].Start < result[j].Start
		}
		if result[i].Duration != result[j].Duration {
			return result[i].Duration > result[j].Duration
		}
		return result[i].RoomName < result[j].RoomName
	})
	if len(result) > 3 {
		result = result[:3]
	}
	return result
}
func StudyClock(minute int) string      { return fmt.Sprintf("%02d:%02d", minute/60, minute%60) }
func (w StudyWindow) TimeLabel() string { return StudyClock(w.Start) + "–" + StudyClock(w.End) }

// Resolve both full classes and the *physical* slot span of local custom/moved courses.
func studyBusyCell(c model.TimetableCell, custom map[string]model.CustomCourseRecord, moves map[string]model.TimetableRescheduleRecord) (StudyInterval, bool) {
	if r, ok := custom[c.ID]; c.IsCustom && ok {
		if r.TimeMode == "custom" {
			start, a := parseHHMM(r.StartTime)
			end, b := parseHHMM(r.EndTime)
			v := StudyInterval{start, end}
			return v, a && b && validStudyInterval(v)
		}
		if r.SlotType == "base" {
			first, last := r.SlotPeriod, r.SlotPeriod+max(1, r.SlotSpan)-1
			if first < 1 || last > len(BaseSlots) {
				return StudyInterval{}, false
			}
			start, _, a := parseSlotMinutes(BaseSlots[first-1])
			_, end, b := parseSlotMinutes(BaseSlots[last-1])
			return StudyInterval{start, end}, a && b
		}
		if r.SlotPeriod < 1 || r.SlotPeriod > len(CombineSlots) {
			return StudyInterval{}, false
		}
		start, end, ok := parseSlotMinutes(CombineSlots[r.SlotPeriod-1])
		return StudyInterval{start, end}, ok
	}
	if r, ok := moves[c.RescheduleID]; c.IsRescheduled && ok {
		if r.TargetSectionMode != "base" {
			if r.TargetCombineSection < 1 || r.TargetCombineSection > len(CombineSlots) {
				return StudyInterval{}, false
			}
			start, end, ok := parseSlotMinutes(CombineSlots[r.TargetCombineSection-1])
			return StudyInterval{start, end}, ok
		}
	}
	if c.CustomTime != "" {
		start, end, ok := parseSlotMinutes(c.CustomTime)
		v := StudyInterval{start, end}
		return v, ok && validStudyInterval(v)
	}
	if c.SectionIndex < 1 || c.SectionIndex > len(BaseSlots) {
		return StudyInterval{}, false
	}
	start, end, ok := parseSlotMinutes(BaseSlots[c.SectionIndex-1])
	return StudyInterval{start, end}, ok
}

// The editing UI's grid ids identify a position, not a teaching class. Without
// an exact semantic source, keep the original period busy rather than wrongly
// promising free time.
func exactStudyBaseSource(c model.TimetableCell, s model.RescheduleSourceMatch) bool {
	if c.Day != s.OriginDay || c.CourseName != s.CourseName {
		return false
	}
	periods := s.OriginBaseSections
	if len(periods) == 0 {
		periods = []int{s.OriginCombineSection*2 - 1, s.OriginCombineSection * 2}
	}
	found := false
	for _, p := range periods {
		if c.SectionIndex == p {
			found = true
		}
	}
	return found && (s.CourseSeq != "" || s.OriginTeacher != "" || s.OriginLocation != "") &&
		(s.CourseSeq == "" || c.CourseSeq == s.CourseSeq) &&
		(s.OriginTeacher == "" || c.Teacher == s.OriginTeacher) &&
		(s.OriginLocation == "" || c.Location == s.OriginLocation)
}

// PersonalStudyBusy uses the scoped local edits, actual small-section table, and dated exam intervals.
func PersonalStudyBusy(snapshot *model.Snapshot, scope string, week, day int, date Date) ([]StudyBusy, bool) {
	customs, moves := snapshot.ScopedCustomCourses(scope), snapshot.ScopedReschedules(scope)
	cancelled := snapshot.ScopedCancelledCourses(scope)
	out := make([]StudyBusy, 0)
	uncertain := false
	appendCell := func(cell model.TimetableCell, custom map[string]model.CustomCourseRecord, move map[string]model.TimetableRescheduleRecord) {
		r, ok := studyBusyCell(cell, custom, move)
		if !ok {
			uncertain = true
			return
		}
		out = append(out, StudyBusy{StudyInterval: r, Name: cell.CourseName, Location: cell.Location})
	}
	for _, cell := range snapshot.Timetable(true).Cells {
		if cell.Day != day || !IsCourseActiveInWeek(cell.Weeks, week) {
			continue
		}
		removed := false
		for _, r := range moves {
			if r.Week == week && exactStudyBaseSource(cell, r.SourceMatch) {
				removed = true
				break
			}
		}
		for _, r := range cancelled {
			if r.Week == week && exactStudyBaseSource(cell, r.SourceMatch) {
				removed = true
				break
			}
		}
		if !removed {
			appendCell(cell, nil, nil)
		}
	}
	for _, r := range moves {
		target := r.TargetWeek
		if target <= 0 {
			target = r.Week
		}
		if target != week || r.TargetDay != day {
			continue
		}
		appendCell(model.TimetableCell{CourseName: r.SourceMatch.CourseName, Location: r.Location, SectionIndex: r.TargetBaseSection,
			IsRescheduled: true, RescheduleID: r.ID}, nil, map[string]model.TimetableRescheduleRecord{r.ID: r})
	}
	for _, r := range customs {
		if r.Week != week || r.Day != day {
			continue
		}
		appendCell(model.TimetableCell{ID: r.ID, CourseName: r.CourseName, Location: r.Location, IsCustom: true},
			map[string]model.CustomCourseRecord{r.ID: r}, nil)
	}
	for _, exam := range snapshot.Exams() {
		parsed, ok := ParseExamTime(exam.Time)
		if !ok || parsed.Date != date {
			continue
		}
		if !parsed.HasStart || !parsed.HasEnd {
			uncertain = true
			continue
		}
		period := StudyInterval{parsed.StartHour*60 + parsed.StartMinute, parsed.EndHour*60 + parsed.EndMinute}
		if !validStudyInterval(period) {
			uncertain = true
			continue
		}
		out = append(out, StudyBusy{StudyInterval: period, Name: exam.CourseName, Location: exam.Location, Exam: true})
	}
	return out, uncertain
}

// Explicit campus markers are only a warning—not a guessed route or walking duration.
func StudyCampusMismatch(campus, location string) bool {
	for _, a := range []string{"西区", "南区", "东区", "北区"} {
		if strings.Contains(campus, a) {
			for _, b := range []string{"西区", "南区", "东区", "北区"} {
				if a != b && strings.Contains(location, b) {
					return true
				}
			}
		}
	}
	return false
}
