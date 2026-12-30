// Package backup defines the allowlisted, account-independent local file format.
package backup

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	Format     = "BetterHRBUST-portable-backup"
	Version    = 1
	MaxBytes   = 512 * 1024
	MaxCourses = 512
)

type Course struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	Week     int    `json:"week"`
	Day      int    `json:"day"`
	Start    string `json:"start"`
	End      string `json:"end"`
	Location string `json:"location"`
	Teacher  string `json:"teacher"`
	Note     string `json:"note"`
}

type File struct {
	Format     string    `json:"format"`
	Version    int       `json:"version"`
	Semester   *string   `json:"semester,omitempty"`
	Courses    *[]Course `json:"courses,omitempty"`
	Appearance *string   `json:"appearance,omitempty"`
}

var termPattern = regexp.MustCompile(`^[0-9]{4}-[12]$`)
var clockPattern = regexp.MustCompile(`^(?:[01][0-9]|2[0-3]):[0-5][0-9]$`)

func validText(value string, limit int, multiline bool) bool {
	if !utf8.ValidString(value) || len(value) > limit {
		return false
	}
	for _, r := range value {
		if r < 32 && !(multiline && (r == '\n' || r == '\r' || r == '\t')) {
			return false
		}
		if r == 127 || r == utf8.RuneError {
			return false
		}
	}
	return true
}

func (c Course) Valid() bool {
	return validText(c.Name, 256, false) && strings.TrimSpace(c.Name) != "" &&
		(c.Category == "custom" || c.Category == "lab") && c.Week >= 1 && c.Week <= 26 && c.Day >= 1 && c.Day <= 7 &&
		clockPattern.MatchString(c.Start) && clockPattern.MatchString(c.End) && c.Start < c.End &&
		validText(c.Location, 512, false) && validText(c.Teacher, 512, false) && validText(c.Note, 4096, true)
}
func (f File) Validate() error {
	if f.Format != Format || f.Version != Version {
		return errors.New("文件类型或版本不支持")
	}
	if (f.Semester == nil) != (f.Courses == nil) || (f.Courses == nil && f.Appearance == nil) {
		return errors.New("缺少备份内容")
	}
	if f.Courses != nil {
		if !termPattern.MatchString(*f.Semester) || len(*f.Courses) > MaxCourses {
			return errors.New("学期或课程数量不合法")
		}
		for i, c := range *f.Courses {
			if !c.Valid() {
				return fmt.Errorf("第 %d 条课程记录不合法", i+1)
			}
		}
	}
	if f.Appearance != nil && *f.Appearance != "system" && *f.Appearance != "light" && *f.Appearance != "dark" {
		return errors.New("外观模式不支持")
	}
	return nil
}

func Encode(f File) ([]byte, error) {
	f.Format, f.Version = Format, Version
	if err := f.Validate(); err != nil {
		return nil, err
	}
	raw, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return nil, err
	}
	if len(raw) > MaxBytes {
		return nil, errors.New("备份文件太大")
	}
	return raw, nil
}

// Decode validates required keys explicitly instead of silently turning missing strings into empty values.
func Decode(raw []byte) (File, error) {
	var f File
	if len(raw) > MaxBytes || !utf8.Valid(raw) {
		return f, errors.New("备份文件太大或编码有误")
	}
	var root map[string]json.RawMessage
	if err := decodeObject(raw, &root); err != nil {
		return f, err
	}
	for key, v := range root {
		switch key {
		case "format", "version", "semester", "courses", "appearance":
		default:
			return f, errors.New("包含不支持的字段")
		}
		if bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
			return f, errors.New("备份字段缺少值")
		}
	}
	if courses, ok := root["courses"]; ok {
		var elements []json.RawMessage
		if err := json.Unmarshal(courses, &elements); err != nil {
			return f, err
		}
		if len(elements) > MaxCourses {
			return f, errors.New("课程数量过多")
		}
		required := []string{"name", "category", "week", "day", "start", "end", "location", "teacher", "note"}
		for _, elem := range elements {
			var object map[string]json.RawMessage
			if err := decodeObject(elem, &object); err != nil {
				return f, err
			}
			if len(object) != len(required) {
				return f, errors.New("课程字段不完整")
			}
			for _, key := range required {
				v, ok := object[key]
				if !ok || bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
					return f, errors.New("课程字段不完整")
				}
			}
		}
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return f, err
	}
	if err := f.Validate(); err != nil {
		return File{}, err
	}
	return f, nil
}

// Use an object token stream to reject repeated field names deterministically.
func decodeObject(raw []byte, out *map[string]json.RawMessage) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	start, err := dec.Token()
	if err != nil || start != json.Delim('{') {
		return errors.New("备份必须为 JSON 对象")
	}
	m := map[string]json.RawMessage{}
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			return err
		}
		key, ok := token.(string)
		if !ok {
			return errors.New("字段无效")
		}
		if _, exists := m[key]; exists {
			return errors.New("备份存在重复字段")
		}
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return err
		}
		m[key] = value
	}
	end, err := dec.Token()
	if err != nil || end != json.Delim('}') {
		return errors.New("JSON 结尾无效")
	}
	if _, err = dec.Token(); err != io.EOF {
		return errors.New("JSON 结尾存在其他数据")
	}
	*out = m
	return nil
}

func (f File) PlanCourses(currentTerm string, current []Course) (added []Course, duplicates int, err error) {
	if err = f.Validate(); err != nil {
		return
	}
	if f.Courses == nil {
		return
	}
	if currentTerm == "" || currentTerm != *f.Semester {
		return nil, 0, errors.New("备份学期与当前已确认学期不同")
	}
	seen := make(map[Course]struct{}, len(current)+len(*f.Courses))
	for _, c := range current {
		seen[c] = struct{}{}
	}
	for _, c := range *f.Courses {
		if _, ok := seen[c]; ok {
			duplicates++
			continue
		}
		seen[c] = struct{}{}
		added = append(added, c)
	}
	return
}
