package app

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/Glassous/BetterHRBUST/core/backup"
	"github.com/Glassous/BetterHRBUST/core/config"
	"github.com/egoist/mygo"
)

type PortableBackupDraft struct {
	Open                                    bool
	IncludeCourses, IncludeAppearance, Busy bool
	File                                    *backup.File
	Scope                                   string
	Added, Duplicates                       int
	PreviewError, Status                    string
}

func (s *State) ExportPortableBackup() {
	d := &s.Backup
	if d.Busy {
		return
	}
	file := backup.File{Format: backup.Format, Version: backup.Version}
	if d.IncludeCourses {
		_, term, rows, err := s.Writer.PortableCourses()
		if err != nil {
			d.Status = err.Error()
			return
		}
		file.Semester, file.Courses = &term, &rows
	}
	if d.IncludeAppearance {
		mode := "system"
		switch s.ThemeMode {
		case ThemeModeLight:
			mode = "light"
		case ThemeModeDark:
			mode = "dark"
		}
		file.Appearance = &mode
	}
	if _, err := backup.Encode(file); err != nil {
		d.Status = err.Error()
		return
	}
	d.Busy = true
	options := mygo.SaveDialogOptions{Parent: s.Win, Title: "导出本地备份", DefaultPath: "BetterHRBUST-local-backup.json", Filters: []mygo.FileFilter{{Name: "JSON", Extensions: []string{"json"}}}}
	s.runAsync(func() {
		path, err := s.SaveFile(options)
		if err == nil && path != "" {
			if !strings.EqualFold(filepath.Ext(path), ".json") {
				path += ".json"
			}
			err = backup.WriteNewFile(path, file)
		}
		s.Dispatch(func() {
			d.Busy = false
			if err != nil {
				d.Status = "保存失败：" + err.Error()
			} else if path != "" {
				d.Status = "已保存 " + filepath.Base(path)
			}
		})
	})
}

func (s *State) ReadPortableBackup() {
	d := &s.Backup
	if d.Busy {
		return
	}
	d.Busy = true
	options := mygo.OpenDialogOptions{Parent: s.Win, Title: "读取本地备份", Filters: []mygo.FileFilter{{Name: "JSON", Extensions: []string{"json"}}}}
	s.runAsync(func() {
		paths, err := s.OpenFile(options)
		var file backup.File
		if err == nil && len(paths) > 0 {
			file, err = backup.ReadFile(paths[0])
		}
		s.Dispatch(func() {
			d.Busy = false
			if err != nil {
				d.Status = "无法读取备份：" + err.Error()
				d.File = nil
				return
			}
			if len(paths) == 0 {
				return
			}
			d.File = &file
			d.Status = ""
			s.refreshPortablePreview()
		})
	})
}

func (s *State) refreshPortablePreview() {
	d := &s.Backup
	d.Scope = ""
	d.PreviewError = ""
	d.Added, d.Duplicates = 0, 0
	if d.File == nil || d.File.Courses == nil {
		return
	}
	scope, term, rows, err := s.Writer.PortableCourses()
	if err != nil {
		d.PreviewError = err.Error()
		return
	}
	added, dups, err := d.File.PlanCourses(term, rows)
	if err != nil {
		d.PreviewError = err.Error()
		return
	}
	d.Scope = scope
	d.Added, d.Duplicates = len(added), dups
}

func (s *State) RestorePortableCourses() {
	d := &s.Backup
	if d.Busy || d.File == nil || d.Scope == "" || d.Added == 0 {
		return
	}
	file, expected := *d.File, d.Scope
	count, duplicates, err := s.Writer.ImportPortableCourses(file, expected)
	if err != nil {
		d.Status = "未能恢复：" + err.Error()
		return
	}
	s.ReloadSnapshot()
	d.Status = fmt.Sprintf("已恢复 %d 项，跳过重复 %d 项。", count, duplicates)
	s.refreshPortablePreview()
}

func (s *State) RestorePortableAppearance() {
	d := &s.Backup
	if d.File == nil || d.File.Appearance == nil {
		return
	}
	mode := ThemeModeAuto
	switch *d.File.Appearance {
	case "light":
		mode = ThemeModeLight
	case "dark":
		mode = ThemeModeDark
	}
	if !s.DisableIO {
		if _, _, err := config.WriteDesktopTheme(s.DataDir, mode.configValue()); err != nil {
			d.Status = "未能保存外观：" + err.Error()
			return
		}
	}
	s.SetThemeMode(mode)
	d.Status = "外观已恢复。"
}
