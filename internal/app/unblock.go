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

type unblockSourceOption struct {
    id, label, desc string
}

var unblockSourceOptions = []unblockSourceOption{
    {"kugou", "酷狗音乐", "通过酷狗匹配同名歌曲"},
    {"bodian", "波点音乐", "通过波点匹配同名歌曲"},
    {"kuwo", "酷我音乐", "通过酷我匹配同名歌曲"},
    {"pyncmd", "Pyncmd", "通过第三方网易云接口匹配歌曲"},
}

// Playback workers read a single immutable settings snapshot.
type unblockConfig struct {
    enabled bool
    sources []string
    mode string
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
    runner.Mode = cfg.mode
    return runner.Resolve(ctx, t, level)
}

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

// normalizeUnblockSources preserves user priority while rejecting duplicates
// and removed provider IDs. An empty list disables alternate lookups.
func normalizeUnblockSources(selected []string) []string {
    sources := make([]string, 0, len(selected))
    for _, source := range selected {
        for _, option := range unblockSourceOptions {
            if source == option.id && !slices.Contains(sources, source) {
                sources = append(sources, source)
                break
            }
        }
    }
    return sources
}

func (a *app) applyUnblockSettings() {
    if a.unblockState == nil {
        return
    }
    sources := normalizeUnblockSources(a.settings.UnblockSources)
    mode := a.settings.UnblockMode
    if mode != "ordered" && mode != "quality" {
        mode = "fast"
    }
    a.unblockState.config.Store(&unblockConfig{
        enabled: a.settings.UnblockEnabled && len(sources) > 0,
        sources: sources,
        mode: mode,
    })
}

func (a *app) setUnblockSource(id string, enabled bool) {
    sources := normalizeUnblockSources(a.settings.UnblockSources)
    valid := false
    for _, option := range unblockSourceOptions {
        if option.id == id {
            valid = true
            break
        }
    }
    if !valid {
        return
    }
    if enabled && !slices.Contains(sources, id) {
        sources = append(sources, id)
    } else if !enabled {
        sources = slices.DeleteFunc(sources, func(source string) bool { return source == id })
    }
    a.settings.UnblockSources = sources
    a.applyUnblockSettings()
}

// moveUnblockSource reorders enabled sources only, without enabling any
// disabled providers or touching NetEase's playback privileges.
func (a *app) moveUnblockSource(id string, to int) {
    sources := normalizeUnblockSources(a.settings.UnblockSources)
    from := slices.Index(sources, id)
    if from < 0 {
        return
    }
    sources = slices.Delete(sources, from, from+1)
    to = max(0, min(to, len(sources)))
    sources = slices.Insert(sources, to, id)
    a.settings.UnblockSources = sources
    a.applyUnblockSettings()
}

// UI order shows active sources in their saved priority order, then inactive
// sources in the upstream provider order.
func (a *app) orderedUnblockSourceOptions() []unblockSourceOption {
    all := make([]unblockSourceOption, 0, len(unblockSourceOptions))
    for _, id := range normalizeUnblockSources(a.settings.UnblockSources) {
        for _, option := range unblockSourceOptions {
            if option.id == id {
                all = append(all, option)
                break
            }
        }
    }
    for _, option := range unblockSourceOptions {
        if !slices.Contains(a.settings.UnblockSources, option.id) {
            all = append(all, option)
        }
    }
    return all
}

// Privilege hints change only for usable bundled lookup and opted-in songs.
func (a *app) canAttemptUnblock(t *netease.Track) bool {
    return a.unblockState != nil && a.settings.UnblockEnabled &&
        len(a.settings.UnblockSources) > 0 && t != nil && t.ID > 0 &&
        t.ProgramID == 0 && t.LocalPath == ""
}

// queueSongPlayable is shared by the queue's row styling and click handling.
// It does not override together-room sharing restrictions.
func (a *app) queueSongPlayable(t *netease.Track) bool {
    return t != nil && (t.Playable() || a.canAttemptUnblock(t))
}
