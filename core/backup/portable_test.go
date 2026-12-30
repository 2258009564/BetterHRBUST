package backup

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestSharedBackupVectors(t *testing.T) {
	raw, err := os.ReadFile("../../shared/testdata/portable-backup.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Cases []struct {
			Name, Raw string
			Ok        bool
		}
		Existing, Add []Course
		CurrentTerm   string
		Duplicates    int
	}
	if err = json.Unmarshal(raw, &v); err != nil {
		t.Fatal(err)
	}
	for _, c := range v.Cases {
		t.Run(c.Name, func(t *testing.T) {
			f, err := Decode([]byte(c.Raw))
			if (err == nil) != c.Ok {
				t.Fatalf("expected accepted=%v, err=%v", c.Ok, err)
			}
			if c.Ok {
				b, err := Encode(f)
				if err != nil {
					t.Fatal(err)
				}
				f2, err := Decode(b)
				if err != nil || !reflect.DeepEqual(f, f2) {
					t.Fatalf("round trip differs: %+v %v", f2, err)
				}
				if c.Name == "complete" {
					added, duplicates, err := f.PlanCourses(v.CurrentTerm, v.Existing)
					if err != nil || duplicates != v.Duplicates || !reflect.DeepEqual(added, v.Add) {
						t.Fatalf("plan=%v/%d/%v", added, duplicates, err)
					}
					if _, _, err = f.PlanCourses("2027-1", nil); err == nil {
						t.Fatal("wrong term accepted")
					}
					if extra, _, err := f.PlanCourses(v.CurrentTerm, append(v.Existing, v.Add...)); err != nil || len(extra) != 0 {
						t.Fatal("reimport must do nothing")
					}
				}
			}
		})
	}
	if _, err = Decode([]byte(strings.Repeat(" ", MaxBytes+1))); err == nil {
		t.Fatal("oversize accepted")
	}
}
