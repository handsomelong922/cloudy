package app

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/nya-owo/cloudy/internal/music"
	"github.com/nya-owo/cloudy/internal/store"
	"github.com/nya-owo/cloudy/internal/unblock"
)

func TestUnblockPriorityReorderingKeepsSelections(t *testing.T) {
	a := &app{settings: defaultSettings()}
	a.unblockState = &unblockState{runner: unblock.Runner{Executable: "/nonexistent/helper"}}
	a.moveUnblockSource("pyncmd", 0)
	want := []string{"pyncmd", "kugou", "bodian", "kuwo"}
	if !reflect.DeepEqual(a.settings.UnblockSources, want) {
		t.Fatalf("reordered sources = %v, want %v", a.settings.UnblockSources, want)
	}
	if got := a.unblockState.config.Load().sources; !reflect.DeepEqual(got, want) {
		t.Fatalf("resolver got %v, want %v", got, want)
	}
	a.setUnblockSource("bodian", false)
	want = []string{"pyncmd", "kugou", "kuwo"}
	if !reflect.DeepEqual(a.settings.UnblockSources, want) {
		t.Fatalf("disabling must not reset priority: %v", a.settings.UnblockSources)
	}
	a.setUnblockSource("bodian", true)
	want = []string{"pyncmd", "kugou", "kuwo", "bodian"}
	if !reflect.DeepEqual(a.settings.UnblockSources, want) {
		t.Fatalf("re-enabling source must append: %v", a.settings.UnblockSources)
	}
}

func TestUnblockMatchModePublishedImmediately(t *testing.T) {
	a := &app{settings: defaultSettings()}
	a.unblockState = &unblockState{runner: unblock.Runner{Executable: "/nonexistent/helper"}}
	a.settings.UnblockMode = "ordered"
	a.applyUnblockSettings()
	if got := a.unblockState.config.Load().mode; got != "ordered" {
		t.Fatalf("mode = %q", got)
	}
	a.settings.UnblockMode = "quality"
	a.applyUnblockSettings()
	if got := a.unblockState.config.Load().mode; got != "quality" {
		t.Fatalf("quality mode = %q", got)
	}
}

func TestQueueGreySongUsesAudioFallbackWhenEnabled(t *testing.T) {
	a := &app{settings: defaultSettings(), unblockState: &unblockState{}}
	tr := music.Track{Source: music.NetEase, ID: "42", Name: "Unavailable", Unavailable: true}
	if !tr.Unavailable {
		t.Fatal("fixture must be a grey song")
	}
	if !a.queueSongPlayable(&tr) {
		t.Fatal("grey song should be clickable with UNM enabled")
	}
	a.settings.UnblockEnabled = false
	if a.queueSongPlayable(&tr) {
		t.Fatal("grey song clickable after disabling fallback")
	}
	a.settings.UnblockEnabled = true
	a.unblockState = nil
	if a.queueSongPlayable(&tr) {
		t.Fatal("grey song clickable without bundled helper")
	}
}

func TestUnblockSettingsRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	a := &app{settings: loadSettingsFrom(path), unblockState: &unblockState{}}
	a.settings.UnblockMode = "ordered"
	a.moveUnblockSource("pyncmd", 0)
	a.setUnblockSource("kuwo", false)
	if err := a.settings.save(); err != nil {
		t.Fatal(err)
	}
	a.settings = loadSettingsFrom(path)
	a.applyUnblockSettings()
	cfg := a.unblockState.config.Load()
	if !cfg.enabled || cfg.mode != "ordered" || !reflect.DeepEqual(cfg.sources, []string{"pyncmd", "kugou", "bodian"}) {
		t.Fatalf("round trip: %+v", cfg)
	}
	for _, id := range cfg.sources {
		a.setUnblockSource(id, false)
	}
	if err := a.settings.save(); err != nil {
		t.Fatal(err)
	}
	a.settings = loadSettingsFrom(path)
	a.applyUnblockSettings()
	if a.unblockState.config.Load().enabled || len(a.settings.UnblockSources) != 0 {
		t.Fatal("empty selection reset on restart")
	}
}

type queueUnblockMedia struct{}

func (queueUnblockMedia) Stream(context.Context, music.Ref, string) (*music.Stream, error) {
	return nil, music.ErrUnavailable
}
func (queueUnblockMedia) Lyrics(context.Context, music.Ref) (*music.Lyrics, error) {
	return &music.Lyrics{}, nil
}

// Exercise the real bottom-bar queue pane and player, without a network,
// external helper, or an actual audio device.
func TestQueueGreyRowClickReachesAudioFallback(t *testing.T) {
	a := playerBarLayoutApp()
	a.unblockState = &unblockState{}
	a.applyUnblockSettings()
	a.pl.Media = queueUnblockMedia{}
	called := make(chan music.Ref, 1)
	a.pl.ResolveAudio = func(ctx context.Context, tr music.Track, level string) (*music.Stream, error) {
		select {
		case called <- tr.Ref():
		default:
		}
		return nil, unblock.ErrUnavailable
	}
	q := []music.Track{*a.pl.Current(), namedSong(101, "第 2 首"), fixtureTrack(102, music.Track{Name: "第 3 首", Unavailable: true})}
	a.pl.Cue(q)
	tt := playerBarTester(a, 1180)
	button := barElement(t, tt, "播放列表")
	tt.ClickAt(ui.Point{X: button.X + button.W/2, Y: button.Y + button.H/2})
	tt.Advance(time.Second)
	tt.Frame()
	r := barElement(t, tt, "第 3 首")
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if got := a.pl.Current(); got == nil || got.Ref() != q[2].Ref() {
		t.Fatalf("selection did not jump to grey row: %+v", got)
	}
	select {
	case got := <-called:
		if got != q[2].Ref() {
			t.Fatalf("fallback requested for %v", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no fallback after official unavailable")
	}
	if !q[2].Unavailable {
		t.Fatal("queue click changed official privileges")
	}
}

// v1.5.2 fork field names, with numeric keys for per-song and user maps.
// Check both the migrated record and its rollback-compatible sibling.
func TestUnblockUpgradeFromFork152(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	old := `{"quality":"lossless","unblockEnabled":true,"unblockSources":["pyncmd","kuwo","kugou"],"unblockMode":"ordered","appearance":"dark","barDocked":true,"updateChecks":false,"updateInstall":false,"volume":0.37,"lyricShift":{"42":-100},"sidebarPlaylistOrder":{"7":[20,10]}}`
	if err := os.WriteFile(path, []byte(old), 0600); err != nil {
		t.Fatal(err)
	}
	useRecords(t, dir)
	if store.Path(path) == path {
		t.Fatal("upgrade did not produce a v2 record")
	}
	want := []string{"pyncmd", "kuwo", "kugou"}
	check := func(s settings) {
		t.Helper()
		if !s.loaded || s.Quality != "lossless" || !s.UnblockEnabled || s.UnblockMode != "ordered" || !reflect.DeepEqual(s.UnblockSources, want) || s.Appearance != "dark" || !s.BarDocked || s.UpdateChecks || s.UpdateInstall || s.Volume != 0.37 || s.LyricShift[neteaseRef(42)] != -100 || !reflect.DeepEqual(s.SidebarPlaylistOrder[7], []int64{20, 10}) {
			t.Fatal("settings changed during migration")
		}
	}
	s := loadSettingsFrom(path)
	check(s)
	if err := s.save(); err != nil {
		t.Fatal(err)
	}
	useRecords(t, dir)
	check(loadSettingsFrom(path))
	store.Use("", store.Report{})
	check(loadSettingsFrom(path))
}

func TestUnblockControlsFollowSelection(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.UnblockMode = "ordered"
	a.unblockState = &unblockState{}
	a.applyUnblockSettings()
	a.settingsView.open, a.updates = true, true
	a.settingsView.query = "灰色歌曲音源"
	tt := ui.NewTester(a.view, 1200, 1000)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	tt.Frame()
	for _, label := range []string{"启用音源解析", "音源匹配方式", "酷狗音乐", "酷我音乐", "波点音乐", "Pyncmd"} {
		if !tt.HasText(label) {
			t.Fatalf("missing control %s", label)
		}
	}
	if err := tt.Click("酷我音乐"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := a.unblockState.config.Load().sources; !reflect.DeepEqual(got, []string{"kugou", "bodian", "pyncmd"}) {
		t.Fatalf("after disabling: %v", got)
	}
	if err := tt.Click("酷我音乐"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := a.unblockState.config.Load().sources; !reflect.DeepEqual(got, []string{"kugou", "bodian", "pyncmd", "kuwo"}) {
		t.Fatalf("after re-enabling: %v", got)
	}
}
