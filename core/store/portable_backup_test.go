package store

import (
	"github.com/Glassous/BetterHRBUST/core/backup"
	"github.com/Glassous/BetterHRBUST/core/model"
	"reflect"
	"testing"
)

func TestPortableBackupAtomicScopedMerge(t *testing.T) {
	w := NewWriter(t.TempDir())
	first := putScope(t, w, "sample-a", "a", "46", "2", true)
	if _, _, err := w.UpsertCustomCourse(model.CustomCourseRecord{AcademicScope: first, ID: "existing", Category: "lab", CourseName: "已有", Week: 3, Day: 1, SlotType: "combine", SlotPeriod: 1}); err != nil {
		t.Fatal(err)
	}
	scope, term, existing, err := w.PortableCourses()
	if err != nil || scope != first || term != "2026-2" || len(existing) != 1 || existing[0].Start != "08:10" || existing[0].End != "09:50" {
		t.Fatalf("bad export %s %s %+v %v", scope, term, existing, err)
	}
	extra := backup.Course{Name: "新加🙂", Category: "custom", Week: 6, Day: 4, Start: "11:00", End: "12:00", Location: "A310", Note: " 保留空格\n"}
	rows := append(append([]backup.Course(nil), existing...), extra, extra)
	f := backup.File{Format: backup.Format, Version: 1, Semester: &term, Courses: &rows}
	raw, err := backup.Encode(f)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := backup.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	second := putScope(t, w, "sample-b", "b", "46", "2", true)
	if count, _, err := w.ImportPortableCourses(parsed, scope); err == nil || count != 0 {
		t.Fatal("old confirmation applied to other account")
	}
	if _, _, err := w.UpsertCustomCourse(model.CustomCourseRecord{AcademicScope: second, ID: "other", Category: "lab", CourseName: "另一账户", Week: 3, Day: 1, SlotType: "base", SlotPeriod: 2, SlotSpan: 2}); err != nil {
		t.Fatal(err)
	}
	putScope(t, w, "sample-a", "a", "46", "2", true)
	if count, dups, err := w.ImportPortableCourses(parsed, scope); err != nil || count != 1 || dups != 2 {
		t.Fatalf("import %d %d %v", count, dups, err)
	}
	_, _, merged, err := w.PortableCourses()
	if err != nil || !reflect.DeepEqual(merged, []backup.Course{existing[0], extra}) {
		t.Fatalf("merge lost values: %+v %v", merged, err)
	}
	if count, dups, err := w.ImportPortableCourses(parsed, scope); err != nil || count != 0 || dups != 3 {
		t.Fatalf("reimport %d %d %v", count, dups, err)
	}
	putScope(t, w, "sample-b", "b", "46", "2", true)
	_, _, other, err := w.PortableCourses()
	if err != nil || len(other) != 1 || other[0].Name != "另一账户" || other[0].Start != "09:05" || other[0].End != "10:55" {
		t.Fatalf("other account affected: %+v %v", other, err)
	}
	putScope(t, w, "sample-a", "a", "46", "1", true)
	if count, _, err := w.ImportPortableCourses(parsed, model.MakeAcademicScope("sample-a", "a", "46", "1")); err == nil || count != 0 {
		t.Fatal("wrong term imported")
	}
}

func TestPortableBackupDoesNotOverwriteMalformedCache(t *testing.T) {
	w := NewWriter(t.TempDir())
	scope := putScope(t, w, "a", "a", "46", "2", true)
	term := "2026-2"
	rows := []backup.Course{{Name: "test", Category: "lab", Week: 1, Day: 1, Start: "08:10", End: "09:50"}}
	f := backup.File{Format: backup.Format, Version: 1, Semester: &term, Courses: &rows}
	raw := "[{broken"
	if _, err := w.Apply(Patch{Set: map[string]string{model.KeyTimetableCustom: raw}}); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := w.PortableCourses(); err == nil {
		t.Fatal("malformed cache exported")
	}
	if _, _, err := w.ImportPortableCourses(f, scope); err == nil {
		t.Fatal("malformed cache overwritten")
	}
	if actual, _, err := w.ReadKey(model.KeyTimetableCustom); err != nil || actual != raw {
		t.Fatal("original corrupt data was modified")
	}
}
