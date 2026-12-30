package campus

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/Glassous/BetterHRBUST/core/academic"
	"github.com/Glassous/BetterHRBUST/core/model"
)

type StudyResult struct {
	Date            string                         `json:"date"`
	Campus          string                         `json:"campus"`
	Building        string                         `json:"building"`
	Message         string                         `json:"message,omitempty"`
	Ready           bool                           `json:"ready"`
	Recommendations []academic.StudyRecommendation `json:"recommendations"`
}

func compactStudyLabel(s string) string { return strings.Join(strings.Fields(s), "") }

var studySeasonPattern = regexp.MustCompile(`^(\d{4})(?:-\d{4})?(?:学年)?(春|秋)`)

func studySeason(s string) string {
	m := studySeasonPattern.FindStringSubmatch(compactStudyLabel(s))
	if len(m) != 3 {
		return ""
	}
	return m[1] + m[2]
}

// RecommendStudyRooms uses this specific verified day, never weekly aggregate cells from absent dates.
func RecommendStudyRooms(snapshot *model.Snapshot, schedule ClassroomWeekSchedule, campus, building string, week, day int, now time.Time, opts academic.StudyOptions) StudyResult {
	out := StudyResult{Campus: campus, Building: building, Recommendations: []academic.StudyRecommendation{}}
	local := now.In(time.FixedZone("HRBUST", 8*3600))
	today := academic.Date{Year: local.Year(), Month: int(local.Month()), Day: local.Day()}
	if snapshot == nil || !snapshot.LoggedIn() || snapshot.SessionExpired() {
		out.Message = "先登录并同步完整个人课表"
		return out
	}
	scope := snapshot.VerifiedStudyScopeAt(today.String())
	if scope == "" {
		out.Message = "先刷新完整课表与考试安排"
		return out
	}
	sem, ok := academic.SemesterOn(today)
	if !ok || week < 1 || week > sem.TeachingWeeks || day < 1 || day > 7 {
		out.Message = "请选择校历已收录的教学日"
		return out
	}
	date, ok := academic.WeekDayDate(0, week, day, today)
	if !ok {
		out.Message = "所选教学日无法确认"
		return out
	}
	out.Date = date.String()
	if date.Before(today) {
		out.Message = "所选日期已经结束，请选择今天或未来"
		return out
	}
	if date == today {
		opts.NotBefore = max(opts.NotBefore, local.Hour()*60+local.Minute())
	}
	var verified *ClassroomDaySchedule
	expectedDate := fmt.Sprintf("%d-%d", date.Month, date.Day)
	for i := range schedule.Days {
		v := &schedule.Days[i]
		var month, dayNumber int
		_, err := fmt.Sscanf(v.Date, "%d-%d", &month, &dayNumber)
		if v.DayVerified && v.Week == week && v.Day == day && compactStudyLabel(v.BuildingName) == compactStudyLabel(building) &&
			studySeason(v.Semester) != "" && studySeason(v.Semester) == studySeason(sem.Label) && err == nil && fmt.Sprintf("%d-%d", month, dayNumber) == expectedDate {
			verified = v
			break
		}
	}
	if verified == nil {
		out.Message = "占用表尚未核对所选楼栋、教学周与日期，请重新查询"
		return out
	}
	complete := false
	for _, room := range verified.Rooms {
		if room.OccupancyVerified {
			complete = true
			break
		}
	}
	if !complete {
		out.Message = "教务未返回完整的教室占用格"
		return out
	}
	busy, uncertain := academic.PersonalStudyBusy(snapshot, scope, week, day, date)
	if uncertain {
		out.Message = "当天有课程或考试时间待核实，确认后再推荐"
		return out
	}
	out.Ready = true
	out.Recommendations = academic.RankStudyRooms(verified.Rooms, day, busy, opts)
	if len(out.Recommendations) == 0 {
		out.Message = fmt.Sprintf("本楼当天没有满足%d分钟的已核验空档", opts.MinMinutes)
	}
	return out
}
