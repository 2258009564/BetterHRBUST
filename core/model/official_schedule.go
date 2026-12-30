package model

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
)

// OfficialScheduleRow contains only semantic fields from the school's timetable.
// Grid IDs identify positions, not course instances.
type OfficialScheduleRow struct {
	CourseName   string `json:"courseName"`
	CourseSeq    string `json:"courseSeq"`
	Teacher      string `json:"teacher"`
	HoursType    string `json:"hoursType"`
	Day          int    `json:"day"`
	SectionIndex int    `json:"sectionIndex"`
	Weeks        string `json:"weeks"`
	Location     string `json:"location"`
}
type OfficialScheduleJournal struct {
	Version   int                   `json:"version"`
	Scope     string                `json:"scope"`
	Reference []OfficialScheduleRow `json:"reference"`
	Latest    []OfficialScheduleRow `json:"latest"`
	Read      bool                  `json:"read"`
}
type OfficialScheduleChange struct {
	Label  string               `json:"label"`
	Before *OfficialScheduleRow `json:"before"`
	After  *OfficialScheduleRow `json:"after"`
	Notes  []string             `json:"notes,omitempty"`
}

func (row OfficialScheduleRow) Valid() bool {
	return strings.TrimSpace(row.CourseName) != "" && row.Day >= 1 && row.Day <= 7 && row.SectionIndex >= 1 && row.SectionIndex <= 6
}
func (j OfficialScheduleJournal) Valid() bool {
	if j.Version != 1 || j.Scope == "" || j.Reference == nil || j.Latest == nil {
		return false
	}
	for _, rows := range [][]OfficialScheduleRow{j.Reference, j.Latest} {
		for _, r := range rows {
			if !r.Valid() {
				return false
			}
		}
	}
	return true
}

// Revision freezes what the reader actually saw. Toggling the read state itself does not change it.
func (j OfficialScheduleJournal) Revision() string {
	j.Read = false
	b, _ := json.Marshal(j)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
func (s *Snapshot) OfficialScheduleJournalAt(date string) (OfficialScheduleJournal, bool) {
	var j OfficialScheduleJournal
	if json.Unmarshal([]byte(s.raw[KeyOfficialScheduleJournal]), &j) != nil || !j.Valid() || j.Scope != s.AcademicScopeAt(date) {
		return OfficialScheduleJournal{}, false
	}
	return j, true
}
