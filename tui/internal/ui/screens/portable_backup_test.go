package screens

import (
	"encoding/json"
	"github.com/Glassous/BetterHRBUST/core/backup"
	"github.com/Glassous/BetterHRBUST/core/config"
	"github.com/Glassous/BetterHRBUST/core/model"
	"github.com/Glassous/BetterHRBUST/core/query"
	"github.com/Glassous/BetterHRBUST/core/store"
	"github.com/Glassous/BetterHRBUST/tui/internal/ui"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPortableBackupSettingsPreviewAndRestore(t *testing.T) {
	deps := wave2TestDeps(t)
	dir := t.TempDir()
	w := store.NewWriter(dir)
	scope := model.MakeAcademicScope("a", "b", "46", "2")
	date := model.CampusDateString(time.Now())
	table := model.Timetable{CompleteGrid: true, VerifiedStudyScope: scope}
	enc := func(v any) string { raw, _ := json.Marshal(v); return string(raw) }
	if _, err := w.Apply(store.Patch{Set: map[string]string{model.KeyProfile: enc(model.Profile{StudentNumber: "a", InternalID: "b"}),
		model.KeyAcademicTerm:     enc(model.AcademicTermContext{Scope: scope, StartDate: date, ThroughDate: date}),
		model.KeyTimetableCombine: enc(table), model.KeyTimetableBase: enc(table)}}); err != nil {
		t.Fatal(err)
	}
	raw, err := w.ReadKeys()
	if err != nil {
		t.Fatal(err)
	}
	deps.Service = query.New(model.NewFromPairs(dir, raw), deps.Clock, "test")
	s := NewSettings(deps).(*Settings)
	s.SetSize(110, 30)
	if !strings.Contains(s.View(), "备份内容") {
		t.Fatal("backup settings entry missing")
	}
	s.backupMode = 2
	if toast := s.exportPortableBackup(filepath.Join(dir, "ansi.json"))().(ui.ToastMsg); toast.Level != "fail" {
		t.Fatal("unsupported ANSI theme exported")
	}
	s.deps.Config.UI.Theme = config.ThemeDark
	path := filepath.Join(dir, "export.json")
	if toast := s.commitText("导出备份文件", path)().(ui.ToastMsg); toast.Level == "fail" {
		t.Fatal(toast.Text)
	}
	f, err := backup.ReadFile(path)
	if err != nil || f.Courses == nil || f.Appearance == nil {
		t.Fatal("missing exported content")
	}
	path = filepath.Join(dir, "restore.json")
	rows := []backup.Course{{Name: "课", Category: "custom", Week: 2, Day: 3, Start: "10:10", End: "10:55"}}
	f.Courses = &rows
	if err := backup.WriteNewFile(path, f); err != nil {
		t.Fatal(err)
	}
	if toast := s.commitText("读取备份文件", path)().(ui.ToastMsg); toast.Level == "fail" {
		t.Fatal(toast.Text)
	}
	if s.backupAdded != 1 || s.backupDuplicates != 0 {
		t.Fatal("invalid preview")
	}
	if rows, _ := w.LoadTimetableOverrides(); len(rows.CustomCourses) != 0 {
		t.Fatal("preview modified storage")
	}
	confirm := s.confirmPortableCourses()().(ui.ConfirmMsg)
	if _, ok := confirm.Action().(ui.ReloadMsg); !ok {
		t.Fatal("restore did not reload")
	}
	if rows, _ := w.LoadTimetableOverrides(); len(rows.CustomCourses) != 1 {
		t.Fatal("restore did not write")
	}
	s.readPortableBackup(path)
	if s.backupAdded != 0 || s.backupDuplicates != 1 {
		t.Fatal("reimport not idempotent")
	}
	if _, ok := s.confirmPortableAppearance()().(ui.ConfirmMsg).Action().(ui.ApplyConfigMsg); !ok {
		t.Fatal("appearance not separately confirmed")
	}
}
