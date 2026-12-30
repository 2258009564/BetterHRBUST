package cli

import (
	"fmt"
	"time"

	"github.com/Glassous/BetterHRBUST/core/academic"
	"github.com/Glassous/BetterHRBUST/core/model"
	"github.com/Glassous/BetterHRBUST/core/query"
	"github.com/Glassous/BetterHRBUST/core/store"
)

type scheduleChangesData struct {
	Available bool                           `json:"available"`
	Read      bool                           `json:"read"`
	Changes   []model.OfficialScheduleChange `json:"changes"`
}

func readScheduleChanges(service *query.Service, action *bool) (scheduleChangesData, error) {
	journal, changes := academic.OfficialChangesForSnapshot(service.Snapshot, model.CampusDateString(time.Now()))
	data := scheduleChangesData{Available: journal.Valid(), Read: journal.Read, Changes: changes}
	if data.Changes == nil {
		data.Changes = []model.OfficialScheduleChange{}
	}
	if action != nil {
		if len(changes) == 0 {
			return data, fmt.Errorf("当前没有可确认的教务课表变更")
		}
		if _, err := store.NewWriter(service.Snapshot.Dir).SetOfficialScheduleRead(journal.Scope, journal.Revision(), *action); err != nil {
			return data, err
		}
		data.Read = *action
	}
	return data, nil
}
func renderOfficialChangesText(out *Printer, data scheduleChangesData) {
	if !data.Available {
		out.Line("尚无已确认的教务课表变更基线，请先完整同步。")
		return
	}
	if len(data.Changes) == 0 {
		out.Line("本学期教务课表暂无变化。")
		return
	}
	status := "未读"
	if data.Read {
		status = "已读"
	}
	out.Line(fmt.Sprintf("教务课表变更 · %d 项 · %s", len(data.Changes), status))
	for _, item := range data.Changes {
		row := item.After
		if row == nil {
			row = item.Before
		}
		out.Line("[" + item.Label + "] " + row.CourseName)
		if row.Teacher != "" || row.CourseSeq != "" {
			out.Line("  " + row.Teacher + " · 课序 " + row.CourseSeq)
		}
		if item.Before != nil {
			out.Line("  原安排：" + academic.ScheduleRowDescription(item.Before))
		}
		if item.After != nil {
			out.Line("  新安排：" + academic.ScheduleRowDescription(item.After))
		}
		for _, note := range item.Notes {
			out.Line("  本地安排：" + note)
		}
	}
}
