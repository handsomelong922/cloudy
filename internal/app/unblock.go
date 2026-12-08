package app

import (
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/egoist/mygo"
	"netease-music-mygo/internal/netease"
	"netease-music-mygo/internal/unblock"
)

// setupUnblock is the only app-level integration point. The optional helper
// is shipped inside Cloudy's resources; without it Cloudy acts as upstream.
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
	resolver := unblock.Runner{Executable: exe, Timeout: 12 * time.Second}
	a.pl.ResolveAudio = resolver.Resolve
}

// canAttemptUnblock changes presentation and click eligibility only.
// It does not modify NetEase privilege semantics or download permissions.
func (a *app) canAttemptUnblock(t *netease.Track) bool {
	return a.pl != nil && a.pl.ResolveAudio != nil && t != nil && t.ID > 0 && t.ProgramID == 0 && t.LocalPath == ""
}
