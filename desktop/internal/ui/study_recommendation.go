package ui

import (
	"fmt"
	"time"

	"github.com/Glassous/BetterHRBUST/core/academic"
	"github.com/Glassous/BetterHRBUST/core/campus"
	"github.com/Glassous/BetterHRBUST/core/model"
	"github.com/Glassous/BetterHRBUST/desktop/internal/app"
	"github.com/Glassous/BetterHRBUST/desktop/internal/theme"
	"github.com/egoist/mygo/ui"
	md3e "github.com/imicola/mygo-md3e"
	"github.com/imicola/mygo-md3e/symbols"
	"github.com/imicola/mygo-md3e/tokens"
)

func buildStudyRecommendation(c *ui.Context, s *app.State, week int, campusName, building string) {
	cs := &s.Classroom
	colors := md3e.CurrentTheme(c).Colors
	if md3e.Button(c.Key("study-recommendation-toggle"), "按我的课表找自习室", md3e.ButtonOptions{Variant: md3e.ButtonTonal, Size: tokens.SizeS, LeadingIcon: symbols.Schedule.Draw}).Clicked() {
		cs.StudyOpen = !cs.StudyOpen
	}
	if !cs.StudyOpen {
		return
	}
	mins := []int{30, 45, 60, 90}
	buffers := []int{0, 10, 15, 25}
	if cs.StudyMinIndex < 0 || cs.StudyMinIndex >= len(mins) {
		cs.StudyMinIndex = 1
	}
	if cs.StudyBufferIndex < 0 || cs.StudyBufferIndex >= len(buffers) {
		cs.StudyBufferIndex = 2
	}
	theme.TonalSurfaceCard(c.Key("study-recommendation-card"), func() {
		ui.Column(c).FillWidth().Gap(8).Children(func() {
			md3e.LabelText(c, campusName+" · "+building, md3e.TextOptions{Color: colors.OnSurfaceVariant, Role: tokens.BodySmall})
			if cs.Day == 0 {
				md3e.LabelText(c, "在上方日期范围选择具体星期，即可查看当天自习建议。", md3e.TextOptions{Color: colors.OnSurfaceVariant})
				return
			}
			if cs.Schedule.Busy {
				md3e.LabelText(c, "正在核对教室占用表…", md3e.TextOptions{Color: colors.OnSurfaceVariant})
				return
			}
			ui.Row(c).FillWidth().Wrap().Gap(10).Children(func() {
				selectIndex(c, "study-minutes", "最低自习时长", &cs.StudyMinIndex, []string{"30分钟", "45分钟", "60分钟", "90分钟"}, false, nil)
				selectIndex(c, "study-buffer", "前后各预留", &cs.StudyBufferIndex, []string{"0分钟", "10分钟", "15分钟", "25分钟"}, false, nil)
			})
			now := s.HarbinNow()
			if s.Clock.Location != nil && s.Clock.Today.Year > 0 {
				d := s.Clock.Today
				m := s.Clock.MinuteOfDay
				now = time.Date(d.Year, time.Month(d.Month), d.Day, m/60, m%60, 0, 0, s.Clock.Location)
			}
			schedule := cs.Schedule.Value
			if !cs.Schedule.Ready || cs.Schedule.Stale || cs.Schedule.Error != "" {
				schedule = campus.ClassroomWeekSchedule{}
			}
			result := campus.RecommendStudyRooms(s.Snapshot, schedule, campusName, building, week, cs.Day, now,
				academic.StudyOptions{Buffer: buffers[cs.StudyBufferIndex], MinMinutes: mins[cs.StudyMinIndex]})
			if result.Date != "" {
				md3e.LabelText(c, result.Date+" · 依据教务排课，前后预留由你设置", md3e.TextOptions{Color: colors.OnSurfaceVariant, Role: tokens.LabelMedium})
			}
			if result.Message != "" {
				md3e.LabelText(c, result.Message, md3e.TextOptions{Color: colors.OnSurfaceVariant})
			}
			if !result.Ready {
				if s.Snapshot.VerifiedStudyScopeAt(model.CampusDateString(now)) == "" && md3e.Button(c.Key("study-refresh-personal"), "刷新个人课表", md3e.ButtonOptions{Variant: md3e.ButtonOutlined, Size: tokens.SizeS}).Clicked() {
					s.TriggerSync()
				}
				return
			}
			for _, r := range result.Recommendations {
				ui.Box(c).FillWidth().Height(1).Background(colors.OutlineVariant.Alpha(.5))
				ui.Row(c).FillWidth().Wrap().Gap(6).Justify(ui.SpaceBetween).Children(func() {
					md3e.LabelText(c, r.RoomName, md3e.TextOptions{Role: tokens.TitleSmall, Emphasized: true})
					md3e.LabelText(c, fmt.Sprintf("%s · %d 分钟", r.TimeLabel(), r.Duration), md3e.TextOptions{Color: colors.Primary, Role: tokens.LabelLarge})
				})
				for _, anchor := range []struct {
					value    *academic.StudyBusy
					label    string
					previous bool
				}{{r.Previous, "上一课结束", true}, {r.Next, "下一课开始", false}} {
					if anchor.value == nil || anchor.value.Location == "" {
						continue
					}
					at := anchor.value.Start
					if anchor.previous {
						at = anchor.value.End
					}
					warning := ""
					if academic.StudyCampusMismatch(campusName, anchor.value.Location) {
						warning = " · 跨校区，请留出交通时间"
					}
					md3e.LabelText(c, anchor.label+" "+academic.StudyClock(at)+" · "+anchor.value.Location+warning, md3e.TextOptions{Color: colors.OnSurfaceVariant, Role: tokens.BodySmall})
				}
			}
			if len(result.Recommendations) > 0 {
				md3e.LabelText(c, "到达后确认教室开放；预留时间不是实际步行时间。", md3e.TextOptions{Color: colors.OnSurfaceVariant, Role: tokens.BodySmall})
			}
		})
	}, theme.TonalSurfaceCardOptions{Padding: 16, Radius: theme.RadiusCard})
}
