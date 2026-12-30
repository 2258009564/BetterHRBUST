package screens

import (
	"fmt"
	"strings"
	"time"

	"github.com/Glassous/BetterHRBUST/core/academic"
	"github.com/Glassous/BetterHRBUST/core/campus"
	"github.com/Glassous/BetterHRBUST/tui/internal/ui/components"
	"github.com/Glassous/BetterHRBUST/tui/internal/ui/theme"
)

func (s *Classroom) renderStudy(th theme.Theme) string {
	mins := []int{30, 45, 60, 90}
	buffers := []int{0, 10, 15, 25}
	minMinutes, buffer := mins[s.studyMin], buffers[s.studyBuffer]
	body := []string{fmt.Sprintf("%s · %s", s.currentAreaName(), s.currentBuildingName()), fmt.Sprintf("最低 %d 分钟 · 前后各预留 %d 分钟", minMinutes, buffer)}
	if s.dayFilter == 0 {
		body = append(body, "按 d 选择具体星期。")
	} else if s.loading {
		body = append(body, "正在核对教室占用表…")
	} else if s.errText != "" {
		body = append(body, "占用表未刷新成功，请按 r 重查。")
	} else if s.deps.Service == nil {
		body = append(body, "先登录并同步完整个人课表")
	} else {
		now := time.Now()
		if d := s.deps.Clock.Today; d.Year > 0 {
			loc := s.deps.Clock.Location
			if loc == nil {
				loc = time.FixedZone("HRBUST", 8*3600)
			}
			m := s.deps.Clock.MinuteOfDay
			now = time.Date(d.Year, time.Month(d.Month), d.Day, m/60, m%60, 0, 0, loc)
		}
		result := campus.RecommendStudyRooms(s.deps.Service.Snapshot, s.sched, s.currentAreaName(), s.currentBuildingName(), s.week, s.dayFilter, now,
			academic.StudyOptions{MinMinutes: minMinutes, Buffer: buffer})
		if result.Date != "" {
			body = append(body, result.Date+" · 依据教务排课")
		}
		if result.Message != "" {
			body = append(body, result.Message)
		}
		for _, r := range result.Recommendations {
			body = append(body, th.Heading().Render(fmt.Sprintf("%s  %s · %d 分钟", r.RoomName, r.TimeLabel(), r.Duration)))
			if r.Previous != nil && r.Previous.Location != "" {
				warning := ""
				if academic.StudyCampusMismatch(s.currentAreaName(), r.Previous.Location) {
					warning = " · 跨校区"
				}
				body = append(body, "上一课结束 "+academic.StudyClock(r.Previous.End)+" · "+r.Previous.Location+warning)
			}
			if r.Next != nil && r.Next.Location != "" {
				warning := ""
				if academic.StudyCampusMismatch(s.currentAreaName(), r.Next.Location) {
					warning = " · 跨校区"
				}
				body = append(body, "下一课开始 "+academic.StudyClock(r.Next.Start)+" · "+r.Next.Location+warning)
			}
		}
		if len(result.Recommendations) > 0 {
			body = append(body, "到达后确认教室开放；预留时间并非步行时间。")
		}
	}
	inner := maxInt(14, s.Width-4)
	var wrapped []string
	for _, v := range body {
		wrapped = append(wrapped, components.Wrap(v, inner)...)
	}
	return components.Card{Title: "按我的课表找自习室", Body: strings.Join(wrapped, "\n"),
		Footer: "s:返回教室 · d:日期 · m:时长 · p:预留 · r:查询", Width: s.Width, Height: s.Height, Focused: true}.Render(th)
}
