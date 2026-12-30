package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Glassous/BetterHRBUST/core/academic"
	"github.com/Glassous/BetterHRBUST/core/backup"
	"github.com/Glassous/BetterHRBUST/core/model"
)

func portableTerm(scope string) string {
	var fields []string
	if json.Unmarshal([]byte(scope), &fields) != nil || len(fields) != 4 {
		return ""
	}
	year, err := strconv.Atoi(fields[2])
	if err != nil || year <= 0 {
		return ""
	}
	if year <= 199 {
		year += 1980
	}
	if year > 9999 || (fields[3] != "1" && fields[3] != "2") {
		return ""
	}
	return fmt.Sprintf("%04d-%s", year, fields[3])
}

func portableCourse(record model.CustomCourseRecord) (backup.Course, error) {
	c := backup.Course{Name: record.CourseName, Category: record.Category, Week: record.Week, Day: record.Day,
		Location: record.Location, Teacher: record.Teacher, Note: record.Note}
	if record.TimeMode == "custom" {
		c.Start, c.End = strings.TrimSpace(record.StartTime), strings.TrimSpace(record.EndTime)
	} else {
		slots := academic.CombineSlots[:]
		span := 1
		if record.SlotType == "base" {
			slots = academic.BaseSlots[:]
			span = record.SlotSpan
		}
		if record.SlotPeriod < 1 || record.SlotPeriod > len(slots) || span < 1 || span > 4 || record.SlotPeriod+span-1 > len(slots) {
			return c, errors.New("存在无法导出的手动课程节次")
		}
		a := strings.SplitN(slots[record.SlotPeriod-1], "-", 2)
		b := strings.SplitN(slots[record.SlotPeriod+span-2], "-", 2)
		if len(a) != 2 || len(b) != 2 {
			return c, errors.New("课程节次没有有效时间")
		}
		c.Start, c.End = strings.TrimSpace(a[0]), strings.TrimSpace(b[1])
	}
	if !c.Valid() {
		return c, errors.New("存在无效手动课程，请先检查课程日期和时段")
	}
	return c, nil
}

// Read under the same store constraints as editing; local scope never leaves the application.
func (w *Writer) PortableCourses() (scope string, semester string, courses []backup.Course, err error) {
	path := filepath.Join(w.dir, StorageFileName)
	raw, e := readRawMap(path)
	if e != nil {
		err = e
		return
	}
	snap := model.New(w.dir, path, len(raw) > 0, "", 0, raw)
	scope = snap.VerifiedStudyScopeAt(model.CampusDateString(time.Now()))
	semester = portableTerm(scope)
	if semester == "" {
		err = errors.New("请先同步完整课表，确认当前学期")
		return
	}
	courses = make([]backup.Course, 0)
	records, e := strictPortableRecords(raw)
	if e != nil {
		err = e
		return
	}
	for _, record := range records {
		if record.AcademicScope != scope {
			continue
		}
		c, e := portableCourse(record)
		if e != nil {
			err = e
			return
		}
		courses = append(courses, c)
	}
	return
}

func strictPortableRecords(raw map[string]string) ([]model.CustomCourseRecord, error) {
	records := []model.CustomCourseRecord{}
	if value, ok := raw[model.KeyTimetableCustom]; ok {
		if strings.TrimSpace(value) == "null" {
			return records, nil
		}
		if err := json.Unmarshal([]byte(value), &records); err != nil || records == nil {
			return nil, errors.New("本地手动课程缓存已损坏")
		}
	}
	return records, nil
}

func (w *Writer) ImportPortableCourses(file backup.File, expectedScope string) (added, duplicates int, err error) {
	if expectedScope == "" {
		return 0, 0, errors.New("请先确认当前账号和学期")
	}
	if err = file.Validate(); err != nil {
		return
	}
	path := filepath.Join(w.dir, StorageFileName)
	unlock := lockStorageFile(path)
	defer unlock()
	raw, err := readRawMap(path)
	if err != nil {
		return 0, 0, err
	}
	snap := model.New(w.dir, path, len(raw) > 0, "", 0, raw)
	scope := snap.VerifiedStudyScopeAt(model.CampusDateString(time.Now()))
	if scope == "" || scope != expectedScope {
		return 0, 0, errors.New("账号或学期已变化，请重新打开备份")
	}
	next, err := strictPortableRecords(raw)
	if err != nil {
		return 0, 0, err
	}
	current := []backup.Course{}
	for _, record := range next {
		if record.AcademicScope != scope {
			continue
		}
		c, e := portableCourse(record)
		if e != nil {
			return 0, 0, e
		}
		current = append(current, c)
	}
	fresh, duplicates, err := file.PlanCourses(portableTerm(scope), current)
	if err != nil || len(fresh) == 0 {
		return 0, duplicates, err
	}
	now := time.Now().UnixMilli()
	for _, c := range fresh {
		_, base := academic.ResolveCustomTimeAnchor(c.Start, c.End)
		next = append(next, model.CustomCourseRecord{
			AcademicScope: scope, ID: academic.NewOverrideID("custom"), Kind: "custom", Category: c.Category, CourseName: c.Name,
			Location: c.Location, Teacher: c.Teacher, Week: c.Week, Day: c.Day, TimeMode: "custom", SlotType: "base", SlotPeriod: base,
			SlotSpan: 1, StartTime: c.Start, EndTime: c.End, Note: c.Note, CreatedAt: now, UpdatedAt: now,
		})
	}
	encoded, err := json.Marshal(next)
	if err != nil {
		return 0, 0, err
	}
	if _, err = w.applyLocked(Patch{Set: map[string]string{model.KeyTimetableCustom: string(encoded)}}); err != nil {
		return 0, 0, err
	}
	return len(fresh), duplicates, nil
}
