package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/Glassous/BetterHRBUST/core/academic"
	"github.com/Glassous/BetterHRBUST/core/model"
	"github.com/Glassous/BetterHRBUST/desktop/internal/app"
	"github.com/Glassous/BetterHRBUST/desktop/internal/theme"
	"github.com/egoist/mygo/ui"
	md3e "github.com/imicola/mygo-md3e"
	"github.com/imicola/mygo-md3e/tokens"
)

// The single compact entry stays visible above the timetable (including holiday mode).
// Details use the project's responsive scrollable dialog; no duplicate cards fill the week grid.
func buildOfficialScheduleChanges(c *ui.Context, s *app.State) {
	journal, changes := academic.OfficialChangesForSnapshot(s.Snapshot, model.CampusDateString(time.Now()))
	if len(changes) == 0 && !s.Timetable.OfficialChangesOpen {
		return
	}
	th := md3e.CurrentTheme(c)
	cs := th.Colors
	if len(changes) > 0 {
		theme.TonalSurfaceCard(c.Key("tt-official-changes-entry"), func() {
			ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Wrap().Children(func() {
				ui.Column(c).Grow(1).Gap(3).Children(func() {
					md3e.BodyText(c, fmt.Sprintf("教务课表变更 · %d 项", len(changes)), md3e.TextOptions{Role: tokens.TitleSmall, Color: cs.OnSurface})
					md3e.BodyText(c, "对照教务原安排、新安排与本地修改", md3e.TextOptions{Role: tokens.BodySmall, Color: cs.OnSurfaceVariant})
				})
				label, tone := "未读", theme.StatusPrimary
				if journal.Read {
					label, tone = "已读", theme.StatusNeutral
				}
				theme.StatusPill(c, label, tone, theme.StatusPillOptions{Radius: theme.RadiusBentoTag})
				if md3e.Button(c.Key("tt-official-open"), "查看变更", md3e.ButtonOptions{Variant: md3e.ButtonTonal, Size: tokens.SizeXS}).Clicked() {
					s.Timetable.OfficialChangesOpen = true
				}
			})
		}, theme.TonalSurfaceCardOptions{Padding: 14, Radius: theme.RadiusLarge, ContainerColor: cs.SurfaceContainerLow})
	}
	theme.AlertDialog(c.Key("tt-official-changes-dialog"), &s.Timetable.OfficialChangesOpen, md3e.AlertDialogOptions{
		Headline: "教务课表变更", DismissOnScrim: true, Width: 640,
		Content: func() ui.Element {
			return ui.Column(c).FillWidth().Gap(12).Children(func() {
				if len(changes) == 0 {
					emptyHint(c, cs, "本学期暂无教务课表变化")
					return
				}
				md3e.BodyText(c, "本学期教务已安排的大节课 · 本地课程调整不会改写教务原始数据", md3e.TextOptions{Role: tokens.BodySmall, Color: cs.OnSurfaceVariant})
				for i, change := range changes {
					row := change.After
					if row == nil {
						row = change.Before
					}
					ui.Column(c.Key(fmt.Sprintf("tt-official-row-%d", i))).FillWidth().Gap(6).Children(func() {
						ui.Row(c).FillWidth().Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
							md3e.BodyText(c, row.CourseName, md3e.TextOptions{Role: tokens.TitleSmall, Color: cs.OnSurface}).Grow(1)
							tone := theme.StatusWarning
							if change.Label == "新增排课" {
								tone = theme.StatusPrimary
							}
							if change.Label == "移出课表" {
								tone = theme.StatusDanger
							}
							theme.StatusPill(c, change.Label, tone, theme.StatusPillOptions{Radius: theme.RadiusBentoTag})
						})
						parts := []string{}
						if row.Teacher != "" {
							parts = append(parts, row.Teacher)
						}
						if row.CourseSeq != "" {
							parts = append(parts, "课序 "+row.CourseSeq)
						}
						if len(parts) > 0 {
							md3e.BodyText(c, strings.Join(parts, " · "), md3e.TextOptions{Role: tokens.BodySmall, Color: cs.OnSurfaceVariant})
						}
						if change.Before != nil {
							md3e.BodyText(c, "原安排　"+academic.ScheduleRowDescription(change.Before), md3e.TextOptions{Role: tokens.BodyMedium, Color: cs.OnSurface})
						}
						if change.After != nil {
							md3e.BodyText(c, "新安排　"+academic.ScheduleRowDescription(change.After), md3e.TextOptions{Role: tokens.BodyMedium, Color: cs.OnSurface})
						}
						for _, note := range change.Notes {
							md3e.BodyText(c, "本地安排　"+note, md3e.TextOptions{Role: tokens.BodySmall, Color: cs.Tertiary})
						}
					})
					if i+1 < len(changes) {
						ui.Box(c).FillWidth().Height(1).Background(cs.OutlineVariant)
					}
				}
				label := "标为已读"
				if journal.Read {
					label = "撤销已读"
				}
				if md3e.Button(c.Key("tt-official-read"), label, md3e.ButtonOptions{Variant: md3e.ButtonTonal, Size: tokens.SizeS}).Clicked() {
					if _, err := s.Writer.SetOfficialScheduleRead(journal.Scope, journal.Revision(), !journal.Read); err != nil {
						s.Toast(err.Error())
					}
					s.ReloadSnapshot()
				}
			})
		}, Confirm: &md3e.DialogAction{Label: "关闭"},
	})
}
