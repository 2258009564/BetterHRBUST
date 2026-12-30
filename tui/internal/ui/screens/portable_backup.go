package screens

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/Glassous/BetterHRBUST/core/backup"
	"github.com/Glassous/BetterHRBUST/core/config"
	"github.com/Glassous/BetterHRBUST/core/store"
	"github.com/Glassous/BetterHRBUST/tui/internal/ui"
)

func backupToast(text, level string) tea.Cmd {
	return func() tea.Msg { return ui.ToastMsg{Text: text, Level: level} }
}
func (s *Settings) backupWriter() *store.Writer {
	if s.deps.Service == nil || s.deps.Service.Snapshot == nil {
		return nil
	}
	return store.NewWriter(s.deps.Service.Snapshot.Dir)
}
func (s *Settings) exportPortableBackup(path string) tea.Cmd {
	if path == "" {
		return backupToast("请输入文件路径", "fail")
	}
	if !strings.HasSuffix(strings.ToLower(path), ".json") {
		path += ".json"
	}
	f := backup.File{Format: backup.Format, Version: backup.Version}
	if s.backupMode != 1 {
		w := s.backupWriter()
		if w == nil {
			return backupToast("请先同步完整课表", "fail")
		}
		_, term, rows, err := w.PortableCourses()
		if err != nil {
			return backupToast(err.Error(), "fail")
		}
		f.Semester, f.Courses = &term, &rows
	}
	if s.backupMode != 0 {
		mode := "system"
		switch s.deps.Config.UI.Theme {
		case config.ThemeDark:
			mode = "dark"
		case config.ThemeLight:
			mode = "light"
		case config.ThemeANSI16:
			return backupToast("16 色兼容模式不适用于其他客户端，请仅导出手动课程", "fail")
		}
		f.Appearance = &mode
	}
	if err := backup.WriteNewFile(path, f); err != nil {
		return backupToast("未能保存："+err.Error(), "fail")
	}
	return backupToast("已保存本地备份", "success")
}
func (s *Settings) readPortableBackup(path string) tea.Cmd {
	s.backupFile = nil
	s.backupScope = ""
	s.backupError = ""
	s.backupAdded, s.backupDuplicates = 0, 0
	file, err := backup.ReadFile(path)
	if err != nil {
		return backupToast("无法读取备份："+err.Error(), "fail")
	}
	s.backupFile = &file
	if file.Courses != nil {
		w := s.backupWriter()
		if w == nil {
			s.backupError = "请先同步完整课表"
		} else {
			scope, term, rows, err := w.PortableCourses()
			if err == nil {
				add, dups, e := file.PlanCourses(term, rows)
				err = e
				if err == nil {
					s.backupScope = scope
					s.backupAdded, s.backupDuplicates = len(add), dups
				}
			}
			if err != nil {
				s.backupError = err.Error()
			}
		}
	}
	return backupToast("备份已读取，请选择恢复项", "success")
}
func (s *Settings) backupCourseStatus() string {
	if s.backupFile == nil || s.backupFile.Courses == nil {
		return "无待恢复课程"
	}
	if s.backupError != "" {
		return s.backupError
	}
	return fmt.Sprintf("%s · 新增%d / 重复%d", *s.backupFile.Semester, s.backupAdded, s.backupDuplicates)
}
func (s *Settings) confirmPortableCourses() tea.Cmd {
	if s.backupFile == nil || s.backupFile.Courses == nil {
		return backupToast("请先读取备份", "fail")
	}
	if s.backupError != "" {
		return backupToast(s.backupError, "fail")
	}
	if s.backupAdded == 0 {
		return backupToast("所有课程均已存在", "success")
	}
	file, scope, w := *s.backupFile, s.backupScope, s.backupWriter()
	if w == nil || scope == "" {
		return backupToast("当前学期尚未确认", "fail")
	}
	count, dups := s.backupAdded, s.backupDuplicates
	emit := s.deps.Emit
	return func() tea.Msg {
		return ui.ConfirmMsg{Text: fmt.Sprintf("恢复 %s 学期手动课程：新增 %d 项，跳过重复 %d 项。\n现有课程不删除，确定恢复？", *file.Semester, count, dups), Action: func() tea.Msg {
			n, duplicates, err := w.ImportPortableCourses(file, scope)
			if err != nil {
				return ui.ToastMsg{Text: err.Error(), Level: "fail"}
			}
			if emit != nil {
				emit(ui.ToastMsg{Text: fmt.Sprintf("已恢复 %d 项，跳过重复 %d 项", n, duplicates), Level: "success"})
			}
			return ui.ReloadMsg{}
		}}
	}
}
func (s *Settings) confirmPortableAppearance() tea.Cmd {
	if s.backupFile == nil || s.backupFile.Appearance == nil {
		return backupToast("无待恢复外观", "fail")
	}
	value := *s.backupFile.Appearance
	current := s.deps.Config
	if current.LoadWarning != "" {
		return backupToast(current.LoadWarning, "fail")
	}
	return func() tea.Msg {
		return ui.ConfirmMsg{Text: "应用备份中的外观模式：" + value + "？", Action: func() tea.Msg {
			switch value {
			case "light":
				current.UI.Theme = config.ThemeLight
			case "dark":
				current.UI.Theme = config.ThemeDark
			default:
				current.UI.Theme = config.ThemeAuto
			}
			return ui.ApplyConfigMsg{Config: current, Toast: "外观已恢复"}
		}}
	}
}
