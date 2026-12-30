package cli

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/Glassous/BetterHRBUST/core/backup"
	"github.com/Glassous/BetterHRBUST/core/config"
	"github.com/Glassous/BetterHRBUST/core/store"
)

func runBackupCommand(argv []string, out, errOut *Printer) int {
	usage := "backup export|preview|restore --file FILE [--courses] [--appearance] [--data-dir DIR] [--config FILE] [--json]（restore 需 --yes，并只选择一项）"
	if len(argv) == 0 || argv[0] == "--help" || argv[0] == "-h" {
		out.Line(usage)
		return store.ExitOK
	}
	command := argv[0]
	fs := flag.NewFlagSet("backup", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	path := fs.String("file", "", "JSON 文件")
	dataDir := fs.String("data-dir", "", "教务缓存目录")
	cfgPath := fs.String("config", "", "TUI 配置文件")
	courses := fs.Bool("courses", false, "手动课程")
	appearance := fs.Bool("appearance", false, "外观")
	yes := fs.Bool("yes", false, "确认恢复")
	jsonOutput := fs.Bool("json", false, "JSON 输出")
	respond := func(payload map[string]any, err error) int {
		if err != nil {
			if *jsonOutput {
				printJSON(out, map[string]any{"ok": false, "command": "backup", "error": err.Error()})
			} else {
				errOut.Line(err.Error())
			}
			return store.ExitError
		}
		payload["ok"] = true
		payload["command"] = "backup"
		if *jsonOutput {
			printJSON(out, payload)
		} else {
			out.Line(fmt.Sprint(payload["message"]))
		}
		return store.ExitOK
	}
	if err := fs.Parse(argv[1:]); err != nil {
		return respond(nil, err)
	}
	if fs.NArg() != 0 || *path == "" {
		return respond(nil, fmt.Errorf("%s", usage))
	}
	if command != "export" && command != "preview" && command != "restore" {
		return respond(nil, fmt.Errorf("%s", usage))
	}
	env := store.SystemEnv()
	dir, _ := store.ResolveDataDir(*dataDir, env)
	cfg := *cfgPath
	if cfg == "" {
		cfg, _ = store.ResolveConfigPath(env)
	}
	w := store.NewWriter(dir)
	switch command {
	case "export":
		f := backup.File{Format: backup.Format, Version: backup.Version}
		if *courses {
			_, term, rows, err := w.PortableCourses()
			if err != nil {
				return respond(nil, err)
			}
			f.Semester, f.Courses = &term, &rows
		}
		if *appearance {
			mode := "system"
			settings := config.Load(cfg)
			if settings.LoadWarning != "" {
				return respond(nil, fmt.Errorf("%s", settings.LoadWarning))
			}
			switch settings.UI.Theme {
			case config.ThemeLight:
				mode = "light"
			case config.ThemeDark:
				mode = "dark"
			case config.ThemeANSI16:
				return respond(nil, fmt.Errorf("16 色兼容模式不能跨端迁移"))
			}
			f.Appearance = &mode
		}
		p := *path
		if !strings.HasSuffix(strings.ToLower(p), ".json") {
			p += ".json"
		}
		if err := backup.WriteNewFile(p, f); err != nil {
			return respond(nil, err)
		}
		return respond(map[string]any{"message": "已保存本地备份", "file": p}, nil)
	case "preview":
		f, err := backup.ReadFile(*path)
		if err != nil {
			return respond(nil, err)
		}
		data := map[string]any{}
		message := "备份已读取"
		if f.Courses != nil {
			data["semester"], data["courses"] = *f.Semester, len(*f.Courses)
			_, term, rows, e := w.PortableCourses()
			if e == nil {
				var add []backup.Course
				var dups int
				add, dups, e = f.PlanCourses(term, rows)
				if e == nil {
					data["add"], data["duplicates"] = len(add), dups
					message += fmt.Sprintf(" · %s 学期新增 %d 项，重复 %d 项", *f.Semester, len(add), dups)
				}
			}
			if e != nil {
				data["courseError"] = e.Error()
				message += " · " + e.Error()
			}
		}
		if f.Appearance != nil {
			data["appearance"] = *f.Appearance
			message += " · 外观 " + *f.Appearance
		}
		data["message"] = message
		return respond(data, nil)
	default:
		if !*yes || *courses == *appearance {
			return respond(nil, fmt.Errorf("请先 preview；restore 必须显式提供 --yes 并选择 --courses 或 --appearance 中的一项"))
		}
		f, err := backup.ReadFile(*path)
		if err != nil {
			return respond(nil, err)
		}
		if *courses {
			if f.Courses == nil {
				return respond(nil, fmt.Errorf("文件没有手动课程"))
			}
			scope, _, _, err := w.PortableCourses()
			if err != nil {
				return respond(nil, err)
			}
			added, dups, err := w.ImportPortableCourses(f, scope)
			if err != nil {
				return respond(nil, err)
			}
			return respond(map[string]any{"message": fmt.Sprintf("已恢复 %d 项，跳过重复 %d 项", added, dups), "added": added, "duplicates": dups}, nil)
		}
		if f.Appearance == nil {
			return respond(nil, fmt.Errorf("文件没有外观模式"))
		}
		settings := config.Load(cfg)
		if settings.LoadWarning != "" {
			return respond(nil, fmt.Errorf("%s", settings.LoadWarning))
		}
		switch *f.Appearance {
		case "light":
			settings.UI.Theme = config.ThemeLight
		case "dark":
			settings.UI.Theme = config.ThemeDark
		default:
			settings.UI.Theme = config.ThemeAuto
		}
		if err := settings.Save(); err != nil {
			return respond(nil, err)
		}
		return respond(map[string]any{"message": "外观已恢复", "appearance": *f.Appearance}, nil)
	}
}
