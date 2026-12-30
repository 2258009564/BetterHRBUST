package ui

import (
	"fmt"
	"github.com/Glassous/BetterHRBUST/desktop/internal/app"
	"github.com/Glassous/BetterHRBUST/desktop/internal/theme"
	"github.com/egoist/mygo/ui"
	md3e "github.com/imicola/mygo-md3e"
	"github.com/imicola/mygo-md3e/tokens"
)

func buildPortableBackupDialog(c *ui.Context, s *app.State) {
	d := &s.Backup
	if !d.Open {
		return
	}
	theme.AlertDialog(c.Key("settings-portable-backup-dialog"), &d.Open, md3e.AlertDialogOptions{
		Headline: "本地备份", Width: 620,
		Content: func() ui.Element {
			return ui.Column(c).FillWidth().Gap(12).Children(func() {
				md3e.TextWith(c, "迁移手动课程和外观；不包含教务账号、密码、AI Key 或成绩。", md3e.TextOptions{Role: tokens.BodyMedium})
				ui.Row(c).Wrap().Gap(10).Children(func() {
					md3e.Checkbox(c.Key("backup-include-courses"), &d.IncludeCourses, md3e.CheckboxOptions{Label: "本学期手动课程"})
					md3e.Checkbox(c.Key("backup-include-appearance"), &d.IncludeAppearance, md3e.CheckboxOptions{Label: "外观模式"})
				})
				if d.IncludeCourses {
					md3e.TextWith(c, "明文 JSON 会包含你填写的地点、教师和备注。", md3e.TextOptions{Role: tokens.BodySmall})
				}
				ui.Row(c).Wrap().Gap(8).Children(func() {
					if md3e.Button(c.Key("backup-export"), "导出所选内容", md3e.ButtonOptions{Variant: md3e.ButtonFilled, Disabled: d.Busy || (!d.IncludeCourses && !d.IncludeAppearance)}).Clicked() {
						s.ExportPortableBackup()
					}
					if md3e.Button(c.Key("backup-read"), "读取备份文件", md3e.ButtonOptions{Variant: md3e.ButtonOutlined, Disabled: d.Busy}).Clicked() {
						s.ReadPortableBackup()
					}
				})
				if d.Status != "" {
					md3e.TextWith(c, d.Status, md3e.TextOptions{Role: tokens.BodySmall})
				}
				if d.File != nil {
					md3e.TextWith(c, "恢复预览", md3e.TextOptions{Role: tokens.TitleSmall, Emphasized: true})
					if d.File.Courses != nil {
						md3e.TextWith(c, fmt.Sprintf("学期 %s · %d 项手动课程", *d.File.Semester, len(*d.File.Courses)), md3e.TextOptions{Role: tokens.BodyMedium})
						if d.PreviewError != "" {
							md3e.TextWith(c, d.PreviewError, md3e.TextOptions{Role: tokens.BodySmall})
						} else {
							md3e.TextWith(c, fmt.Sprintf("新增 %d 项，跳过重复 %d 项。现有课程不删除。", d.Added, d.Duplicates), md3e.TextOptions{Role: tokens.BodySmall})
							if md3e.Button(c.Key("backup-restore-courses"), "恢复手动课程", md3e.ButtonOptions{Variant: md3e.ButtonFilled, Disabled: d.Busy || d.Added == 0}).Clicked() {
								s.RestorePortableCourses()
							}
						}
					}
					if d.File.Appearance != nil {
						label := map[string]string{"system": "跟随系统", "light": "浅色", "dark": "深色"}[*d.File.Appearance]
						ui.Row(c).Wrap().Gap(8).Children(func() {
							md3e.TextWith(c, "外观："+label, md3e.TextOptions{Role: tokens.BodyMedium})
							if md3e.Button(c.Key("backup-restore-appearance"), "应用此外观", md3e.ButtonOptions{Variant: md3e.ButtonOutlined, Disabled: d.Busy}).Clicked() {
								s.RestorePortableAppearance()
							}
						})
					}
					if md3e.Button(c.Key("backup-cancel-preview"), "取消预览", md3e.ButtonOptions{Variant: md3e.ButtonText}).Clicked() {
						d.File = nil
					}
				}
			})
		}, Confirm: &md3e.DialogAction{Label: "关闭"},
	})
}
