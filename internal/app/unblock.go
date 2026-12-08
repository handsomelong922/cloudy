package app

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"netease-music-mygo/internal/netease"
	"netease-music-mygo/internal/unblock"
)

// All new behavior is kept here. Existing playback/UI files only call hooks.
var unblockSourceOptions = []struct {
	id, label, desc string
}{
	{"kugou", "酷狗音乐", "通过酷狗匹配同名歌曲"},
	{"bodian", "波点音乐", "通过波点匹配同名歌曲"},
	{"kuwo", "酷我音乐", "通过酷我匹配同名歌曲"},
	{"pyncmd", "Pyncmd", "通过第三方网易云接口匹配歌曲"},
}

// The UI thread publishes immutable snapshots for background audio lookups.
type unblockConfig struct {
	enabled bool
	sources []string
}

type unblockState struct {
	runner unblock.Runner
	config atomic.Pointer[unblockConfig]
}

func (s *unblockState) Resolve(ctx context.Context, t netease.Track, level string) (*netease.Stream, error) {
	cfg := s.config.Load()
	if cfg == nil || !cfg.enabled {
		return nil, unblock.ErrUnavailable
	}
	runner := s.runner
	runner.Sources = cfg.sources
	return runner.Resolve(ctx, t, level)
}

// setupUnblock is the only startup integration point. Without the bundled
// executable, the original player stays unchanged.
func (a *app) setupUnblock() {
	dir, err := mygo.App.Path(mygo.PathResources)
	if err != nil {
		return
	}
	name := "unm-helper"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	exe := filepath.Join(dir, name)
	info, err := os.Stat(exe)
	if err != nil || info.IsDir() {
		return
	}
	a.unblockState = &unblockState{runner: unblock.Runner{Executable: exe, Timeout: 12 * time.Second}}
	a.applyUnblockSettings()
	a.pl.ResolveAudio = a.unblockState.Resolve
}

// applyUnblockSettings is called on the UI thread when a source toggle
// changes, so in-flight requests keep their old immutable source list.
func (a *app) applyUnblockSettings() {
	if a.unblockState == nil {
		return
	}
	var sources []string
	for _, option := range unblockSourceOptions {
		if slices.Contains(a.settings.UnblockSources, option.id) {
			sources = append(sources, option.id)
		}
	}
	a.unblockState.config.Store(&unblockConfig{
		enabled: a.settings.UnblockEnabled && len(sources) > 0,
		sources: sources,
	})
}

func (a *app) setUnblockSource(id string, enabled bool) {
	var sources []string
	for _, option := range unblockSourceOptions {
		keep := slices.Contains(a.settings.UnblockSources, option.id)
		if option.id == id {
			keep = enabled
		}
		if keep {
			sources = append(sources, option.id)
		}
	}
	a.settings.UnblockSources = sources
	a.applyUnblockSettings()
}

// canAttemptUnblock changes UI eligibility, without modifying NetEase
// privileges, downloading, or the original playback behavior.
func (a *app) canAttemptUnblock(t *netease.Track) bool {
	return a.unblockState != nil && a.settings.UnblockEnabled &&
		len(a.settings.UnblockSources) > 0 && t != nil && t.ID > 0 &&
		t.ProgramID == 0 && t.LocalPath == ""
}
