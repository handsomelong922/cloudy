package app

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
	"github.com/nya-owo/cloudy/internal/plugin"
)

// moreToCome is all a release says of other sources.
const moreToCome = "更多音源，敬请期待"

// runsVersion has the app be version for the test.
func runsVersion(t *testing.T, version string) {
	t.Helper()
	was := appVersion
	appVersion = func() string { return version }
	t.Cleanup(func() { appVersion = was })
}

// bundledApp is an app with the NetEase plugin Cloudy carries, and nobody
// signed in.
func bundledApp(t *testing.T) *app {
	t.Helper()
	withSources(t)
	a := newTestApp()
	a.settings = defaultSettings()
	dir := t.TempDir()
	installedNetEase(t, dir)
	installed, err := discoverPlugins(dir, t.TempDir(), plugin.Host{Sources: sources, Secrets: pluginSecrets{testPluginSecrets{}}})
	if err != nil {
		t.Fatal(err)
	}
	a.plugins.installed = installed
	t.Cleanup(func() { installed[music.NetEase].Close() })
	return a
}

// quiet fails for each text shown that speaks of plugins or other sources,
// except exact labels for the bundled grey-song resolver where expected.
func quiet(t *testing.T, tt *ui.Tester, where string, allowed ...string) {
	t.Helper()
	for _, text := range tt.Texts() {
		if text != moreToCome && !slices.Contains(allowed, text) && (strings.Contains(text, "插件") || strings.Contains(text, "音源") || strings.Contains(text, "主平台")) {
			t.Errorf("%s says %q", where, text)
		}
	}
}

// A release says nothing of external plugins, on any page of the settings,
// in their search, the login window or the board; a preview does. The fork's
// bundled fallback is not a plugin; it stays visible on Playback.
func TestReleaseHidesPlugins(t *testing.T) {
	for _, version := range []string{"1.5.5", "1.5.5-preview.6"} {
		runsVersion(t, version)
		release := version == "1.5.5"
		a := bundledApp(t)
		a.unblockState = &unblockState{}
		a.settings.UnblockMode = "ordered"
		a.applyUnblockSettings()
		if a.showsPlugins() == release {
			t.Fatalf("%s: speaks of plugins: %v", version, !release)
		}
		tt := ui.NewTester(a.view, 1200, 3000)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		settle(tt)
		if release {
			quiet(t, tt, "the home page")
		}

		a.login.open, a.login.pick = true, music.NetEase
		a.redraw()
		settle(tt)
		if tt.HasText(moreToCome) != release || tt.HasText("添加插件…") == release {
			t.Errorf("%s: the login window: %q", version, tt.Texts())
		}
		if release {
			quiet(t, tt, "the login window")
		}
		a.login.open = false

		a.openSettings()
		settle(tt)
		if _, ok := tt.Find("设置分类：插件"); ok == release {
			t.Errorf("%s: the plugins' page is listed: %v", version, ok)
		}
		if release {
			for cat := settingsCategory(0); cat < settingsCategoryCount; cat++ {
				if cat == settingsPlugins {
					continue
				}
				a.settingsView.tab = cat
				a.redraw()
				settle(tt)
				var allowed []string
				if cat == settingsPlayback {
					allowed = []string{"灰色歌曲音源", "启用音源解析", "音源匹配方式", "音源优先级", "设置音源尝试顺序，第一位优先", "快速匹配选择最先响应的音源；按优先级依次尝试；优先音质会等待全部音源，耗时可能较长"}
					for _, label := range []string{"灰色歌曲音源", "启用音源解析", "音源匹配方式", "音源优先级", "酷狗音乐", "波点音乐", "酷我音乐", "Pyncmd"} {
						if !tt.HasText(label) {
							t.Errorf("release playback settings do not show bundled fallback control %q", label)
						}
					}
				}
				quiet(t, tt, "the settings' "+settingsCategories[cat].label, allowed...)
			}
		}
		a.settingsView.query = "插件"
		a.redraw()
		settle(tt)
		if tt.HasText("没有找到「插件」相关的设置") != release {
			t.Errorf("%s: a search for 插件: %q", version, tt.Texts())
		}
	}
}

// The board of a release has no call for sources, and says that NetEase isn't
// ready without speaking of the plugin; the call is kept for a preview.
func TestReleaseBoard(t *testing.T) {
	runsVersion(t, "1.5.5")
	withSources(t)
	real := fetchReleaseNotes
	fetchReleaseNotes = func(context.Context, string) (string, error) { return "- 新功能", nil }
	t.Cleanup(func() { fetchReleaseNotes = real })
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.LastVersion, a.settings.loaded = "1.5.2", true
	a.plugins.installed = map[string]*plugin.Plugin{}
	a.noteVersion("1.5.5")
	a.offerNetEase()
	if w := &a.whatsNew; w.call || !w.plugin || a.settings.SourcesCalled {
		t.Fatalf("the board: %+v, called %v", *w, a.settings.SourcesCalled)
	}
	tt := ui.NewTester(a.view, 1200, 800)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if !tt.HasText("网易云音乐没有准备好") {
		t.Errorf("the board does not say it: %q", tt.Texts())
	}
	quiet(t, tt, "the board")
}

// The home page of a release without NetEase tries it again in one click, and
// says so in its own words when it fails.
func TestReleaseHomeRetries(t *testing.T) {
	runsVersion(t, "1.5.5")
	withSources(t)
	old := fetchNetEase
	fetchNetEase = func(string) (*plugin.Pending, error) { return nil, errors.New("插件坏了") }
	t.Cleanup(func() { fetchNetEase = old })
	a := newTestApp()
	a.settings = defaultSettings()
	a.plugins.installed = map[string]*plugin.Plugin{}
	a.open(route{page: pageHome})
	tt := ui.NewTester(a.view, 1200, 800)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	settle(tt)
	quiet(t, tt, "the home page")
	if err := tt.Click("重试"); err != nil {
		t.Fatal(err)
	}
	if !a.pluginUI.oneClick {
		t.Fatal("重试 did not install the plugin")
	}
	a.plugins.busy, a.plugins.err = false, errors.New("插件坏了")
	a.redraw()
	tt.Frame()
	if a.toast != netEaseFailed {
		t.Errorf("the failure is said as %q", a.toast)
	}
	quiet(t, tt, "the failure")
	if why := music.MissingSongSource("qq"); strings.Contains(why, "插件") {
		t.Errorf("a song of another source says %q", why)
	}
}

// A release takes no plugin from a link, and speaks of plugins once another
// is installed, for it to be turned off or removed.
func TestReleaseWithAnotherPlugin(t *testing.T) {
	runsVersion(t, "1.5.5")
	a := bundledApp(t)
	a.pluginLink("cloudy://install-plugin?repo=someone/else")
	if m := &a.plugins; m.busy || m.link != "" || m.pending != nil {
		t.Fatal("a link starts an install")
	}
	loadPlugin(t, a, `{"id":"kuwo","name":"酷我","version":"0.1.0"}`, matchScript+accountScript)
	if !a.showsPlugins() {
		t.Fatal("the other plugin cannot be reached")
	}
}
