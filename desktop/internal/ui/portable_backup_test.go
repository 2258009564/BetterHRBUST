package ui

import (
	"github.com/Glassous/BetterHRBUST/desktop/internal/app"
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestPortableBackupSettingsAccessInBothThemes(t *testing.T) {
	for _, width := range []int{800, 1280} {
		for _, mode := range []app.ThemeMode{app.ThemeModeLight, app.ThemeModeDark} {
			s := newFixture(t, true, true)
			s.SetThemeMode(mode)
			s.Navigate("settings")
			view := ui.NewTester(BuildView(s), width, 850)
			clickText(t, view, "本地备份")
			if !s.Backup.Open || !view.HasText("导出所选内容") || !view.HasText("读取备份文件") {
				t.Fatalf("backup entry missing width=%d theme=%d", width, mode)
			}
			clickText(t, view, "关闭")
			if s.Backup.Open {
				t.Fatal("backup dialog did not close")
			}
		}
	}
}
