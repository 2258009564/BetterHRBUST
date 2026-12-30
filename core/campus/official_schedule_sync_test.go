package campus

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Glassous/BetterHRBUST/core/academic"
	"github.com/Glassous/BetterHRBUST/core/model"
	"github.com/Glassous/BetterHRBUST/core/store"
)

func TestOfficialScheduleRealSyncThroughWriter(t *testing.T) {
	handler := fakeCampusHandler(t, strings.ReplaceAll(contextHTML, "year=2025", "year=46"))
	var room atomic.Value
	room.Store("A310")
	var incomplete atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/academic/manager/coursearrange/showTimetable.do" {
			handler.ServeHTTP(w, r)
			return
		}
		rows := 6
		if r.URL.Query().Get("sectionType") == "BASE" {
			rows = 12
			if incomplete.Load() {
				rows = 11
			}
		}
		var b strings.Builder
		b.WriteString("<table id='timetable'>")
		for row := 1; row <= rows; row++ {
			b.WriteString("<tr class='infolist_hr_common'><th>节次</th>")
			for day := 1; day <= 7; day++ {
				content := "&nbsp;"
				if row == 1 && day == 1 {
					content = fmt.Sprintf("&lt;&lt;算法&gt;&gt;;2<br>%s<br>教师甲<br>1-16周<br>讲课学时", room.Load())
				}
				fmt.Fprintf(&b, "<td id='%d-%d'>%s</td>", day, row, content)
			}
			b.WriteString("</tr>")
		}
		b.WriteString("</table>")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, b.String())
	}))
	defer srv.Close()
	now := time.Date(2026, 11, 15, 10, 0, 0, 0, time.FixedZone("HRBUST", 8*3600))
	dir := t.TempDir()
	writer := store.NewWriter(dir)
	service := NewService(dir, func() time.Time { return now })
	service.client = NewClientAt(service.session, srv.URL+"/academic/")
	service.SetWriter(func(p Patch) (WriteReport, error) {
		rep, err := writer.Apply(store.Patch{Set: p.Set, Delete: p.Delete})
		return WriteReport{Written: rep.Written, StoragePath: rep.Path, BridgePort: rep.BridgePort, BridgeError: rep.BridgeError}, err
	})
	if _, err := service.Login(context.Background(), LoginRequest{Username: "2023000001", Password: "pw", Captcha: "1234"}); err != nil {
		t.Fatal(err)
	}
	read := func() (model.OfficialScheduleJournal, []model.OfficialScheduleChange) {
		raw, err := writer.ReadKeys()
		if err != nil {
			t.Fatal(err)
		}
		return academic.OfficialChangesForSnapshot(model.NewFromPairs(dir, raw), "2026-11-15")
	}
	sync := func() {
		if _, err := service.Sync(context.Background(), SyncOptions{Account: "2023000001"}); err != nil {
			t.Fatal(err)
		}
	}
	sync()
	j, c := read()
	if !j.Read || len(c) != 0 {
		t.Fatal("first sync reported change")
	}
	room.Store("B407")
	incomplete.Store(true)
	sync()
	_, c = read()
	if len(c) != 0 {
		t.Fatal("partial grid reported change")
	}
	incomplete.Store(false)
	sync()
	j, c = read()
	if !j.Valid() || j.Read || len(c) != 1 || c[0].Before.Location != "A310" || c[0].After.Location != "B407" {
		t.Fatalf("real sync journal invalid: %+v", c)
	}
}
