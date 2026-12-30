package screens

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/Glassous/BetterHRBUST/core/campus"
	"github.com/Glassous/BetterHRBUST/tui/internal/ui"
	"github.com/Glassous/BetterHRBUST/tui/internal/ui/theme"
)

func TestClassroomCoverageActualTUI(t *testing.T) {
	row := func(name string, available int, busy int) string {
		var head, body strings.Builder
		for i := 1; i <= 12; i++ {
			fmt.Fprintf(&head, "<td>第%d节</td>", i)
		}
		for i := 1; i <= available; i++ {
			if i <= busy {
				body.WriteString(`<td><font color="#FF0000">●</font></td>`)
			} else {
				body.WriteString(`<td>&nbsp;</td>`)
			}
		}
		return fmt.Sprintf(`<tr><td>%s</td><td>40</td><td>40</td><td>20</td><td>排椅</td><td>普通教室</td><td><table><tr>%s</tr><tr>%s</tr></table></td></tr>`, name, head.String(), body.String())
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/academic/teacher/teachresource/roomschedulequery.jsdo", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<select name="aid"><option value="A">西区</option></select><select name="buildingid"><option value="B">示例楼</option></select><select name="whichweek"><option value="10">10</option></select><select name="week"><option value="1">周一</option></select>`)
	})
	mux.HandleFunc("/academic/teacher/teachresource/roomschedule_week.jsdo", func(w http.ResponseWriter, r *http.Request) {
		day := r.FormValue("week")
		var items string
		switch day {
		case "1":
			items = row("示例A", 12, 2) + row("示例B", 8, 0)
		case "2":
			items = row("示例B", 12, 0)
		case "3":
			items = row("示例A", 12, 12)
		case "4":
			fmt.Fprint(w, `<table id="title"><tr><td><div>2026秋其他楼 第10周 周四(11-05) 教室占用维护</div></td></tr></table><table class="infolist_tab">`+row("其他楼教室", 12, 0)+`</table>`)
			return
		default:
			http.Error(w, "synthetic failure", 500)
			return
		}
		labels := map[string]string{"1": "周一", "2": "周二", "3": "周三"}
		fmt.Fprintf(w, `<table id="title"><tr><td><div>2026秋示例楼 第10周 %s(11-0%s) 教室占用维护</div></td></tr></table><table class="infolist_tab">%s</table>`, labels[day], day, items)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	dir := t.TempDir()
	data, _ := json.Marshal(map[string]any{"version": 1, "origin": "http://jwzx.hrbust.edu.cn", "source": "test", "updatedAt": time.Now().UnixMilli(), "cookies": []map[string]any{{"name": "JSESSIONID", "value": "ok", "path": "/academic", "host": u.Hostname()}}})
	if err := os.WriteFile(filepath.Join(dir, campus.SessionFileName), data, 0600); err != nil {
		t.Fatal(err)
	}
	svc := campus.NewService(dir, time.Now)
	if err := svc.SetBaseURL(srv.URL); err != nil {
		t.Fatal(err)
	}
	// Verify the exact same real service data reaches the terminal screen.
	schedule, err := svc.ClassroomWeekSchedule(context.Background(), "A", "B", 10, "示例楼")
	if err != nil {
		t.Fatal(err)
	}
	if len(schedule.Days) != 3 || len(schedule.FailedDays) != 4 || !strings.Contains(schedule.Errors[4], "其他教学楼") {
		t.Fatalf("unexpected coverage %+v", schedule.FailedDays)
	}
	deps := ui.Deps{Sync: svc, Themes: ui.NewThemeState(theme.New(theme.ANSI16, theme.TierASCII)), Week: 10}
	s := NewClassroom(deps).(*Classroom)
	s.SetSize(56, 32)
	cmd := s.Init()
	_, next := s.Update(cmd())
	if next != nil {
		s.Update(next())
	}
	press := func(code rune) { s.Update(tea.KeyPressMsg{Code: code, Text: string(code)}) }
	press('d')
	if !strings.Contains(s.View(), "未查完整") {
		t.Fatalf("truncated room not identified: %s", s.View())
	}
	// Switch to missing A on Tuesday: the known B is the first row, unknown A second.
	press('d')
	press('j')
	s.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	detail := s.View()
	if !strings.Contains(detail, "示例A") || !strings.Contains(detail, "周二") || !strings.Contains(detail, "12:未查") {
		t.Fatalf("compact detail isn't truthful: %s", detail)
	}
	if strings.Contains(detail, "周二  1-12:空") {
		t.Fatal("missing row shown as free")
	}
	// A delayed response from an earlier generation with identical area/building/week must not replace the current result.
	current := s.sched
	s.Update(classroomSchedMsg{areaID: s.currentAreaID(), buildingID: s.currentBuildingID(), week: s.week, generation: s.scheduleGeneration - 1, sched: campus.ClassroomWeekSchedule{BuildingName: "旧请求教室"}})
	if s.sched.BuildingName != current.BuildingName || len(s.sched.Rooms) != len(current.Rooms) {
		t.Fatal("delayed older scope response replaced the current grid")
	}
	s.CycleFocus(1)
	if !strings.Contains(s.View(), "空教室查询") {
		t.Fatal("compact return to list failed")
	}
}
