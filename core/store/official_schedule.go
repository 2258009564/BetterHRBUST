package store

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"time"

	"github.com/Glassous/BetterHRBUST/core/academic"
	"github.com/Glassous/BetterHRBUST/core/model"
)

// Augment the exact verified full-sync patch while the same writer lock protects its snapshot.
// A failed or partial fetch (including login alone) cannot advance the reference.
func addOfficialScheduleJournal(raw map[string]string, patch Patch) Patch {
	var ctx model.AcademicTermContext
	var combine, base model.Timetable
	if json.Unmarshal([]byte(patch.Set[model.KeyAcademicTerm]), &ctx) != nil || ctx.Scope == "" ||
		json.Unmarshal([]byte(patch.Set[model.KeyTimetableCombine]), &combine) != nil ||
		json.Unmarshal([]byte(patch.Set[model.KeyTimetableBase]), &base) != nil ||
		!combine.CompleteGrid || !base.CompleteGrid || combine.VerifiedStudyScope != ctx.Scope || base.VerifiedStudyScope != ctx.Scope ||
		(len(combine.Cells) == 0) != (len(base.Cells) == 0) {
		return patch
	}
	current := map[string]string{model.KeyAcademicTerm: patch.Set[model.KeyAcademicTerm], model.KeyProfile: raw[model.KeyProfile]}
	if profile, ok := patch.Set[model.KeyProfile]; ok {
		current[model.KeyProfile] = profile
	}
	if model.NewFromPairs("", current).AcademicScopeAt(ctx.StartDate) != ctx.Scope {
		return patch
	}
	var previous model.OfficialScheduleJournal
	_ = json.Unmarshal([]byte(raw[model.KeyOfficialScheduleJournal]), &previous)
	journal, changed := academic.AdvanceOfficialScheduleJournal(previous, ctx.Scope, combine.Cells)
	if !changed {
		return patch
	}
	encoded, err := json.Marshal(journal)
	if err != nil {
		return patch
	}
	sets := make(map[string]string, len(patch.Set)+1)
	for k, v := range patch.Set {
		sets[k] = v
	}
	sets[model.KeyOfficialScheduleJournal] = string(encoded)
	patch.Set = sets
	return patch
}

// SetOfficialScheduleRead acknowledges exactly the version that was visible to the user.
// The official timetable and local overlays are untouched, and a newer sync cannot be accidentally acknowledged.
func (w *Writer) SetOfficialScheduleRead(scope, revision string, read bool) (WriteReport, error) {
	path := filepath.Join(w.dir, StorageFileName)
	unlock := lockStorageFile(path)
	defer unlock()
	raw, err := readRawMap(path)
	if err != nil {
		return WriteReport{}, err
	}
	s := model.NewFromPairs(w.dir, raw)
	journal, ok := s.OfficialScheduleJournalAt(model.CampusDateString(time.Now()))
	if !ok || journal.Scope != scope || journal.Revision() != revision {
		return WriteReport{}, errors.New("课表变更已有更新，请重新查看后确认")
	}
	journal.Read = read
	b, err := json.Marshal(journal)
	if err != nil {
		return WriteReport{}, err
	}
	return w.applyLocked(Patch{Set: map[string]string{model.KeyOfficialScheduleJournal: string(b)}})
}
