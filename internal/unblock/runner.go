package unblock

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"netease-music-mygo/internal/netease"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

var ErrUnavailable = errors.New("unblock: no alternative audio source")

const resultMarker = "CLOUDY_UNM_RESULT="

var defaultSources = []string{"kugou", "bodian", "kuwo", "pyncmd"}

type Runner struct {
	Executable string
	Sources    []string
	Timeout    time.Duration
}

func Bundled() Runner {
	exe, err := os.Executable()
	if err != nil {
		return Runner{}
	}
	name := "unm-helper"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return Runner{Executable: filepath.Join(filepath.Dir(exe), name), Sources: defaultSources, Timeout: 12 * time.Second}
}

// Resolve invokes only the companion installed beside Cloudy. It does not
// alter global HTTP proxy settings or require a running background service.
func (r Runner) Resolve(ctx context.Context, t netease.Track, _ string) (*netease.Stream, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if t.ID <= 0 || t.ProgramID != 0 || t.LocalPath != "" || strings.TrimSpace(t.Name) == "" || r.Executable == "" {
		return nil, ErrUnavailable
	}
	artists := make([]map[string]any, 0, len(t.Artists))
	for _, a := range t.Artists {
		artists = append(artists, map[string]any{"id": a.ID, "name": a.Name})
	}
	sources := r.Sources
	if len(sources) == 0 {
		sources = defaultSources
	}
	payload := map[string]any{"id": t.ID, "name": t.Name, "duration": t.Duration,
		"album":   map[string]any{"id": t.Album.ID, "name": t.Album.Name},
		"artists": artists, "sources": sources}
	b, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	timeout := r.Timeout
	if timeout <= 0 {
		timeout = 12 * time.Second
	}
	ctx, stop := context.WithTimeout(ctx, timeout)
	defer stop()
	cmd := exec.CommandContext(ctx, r.Executable)
	configureHelperProcess(cmd)
	cmd.Stdin = bytes.NewReader(b)
	var out, errs bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errs
	runErr := cmd.Run()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	info, decodeErr := decodeResult(out.Bytes())
	if decodeErr != nil {
		if runErr != nil {
			return nil, fmt.Errorf("unblock helper: %w", runErr)
		}
		return nil, decodeErr
	}
	return info, nil
}

func decodeResult(out []byte) (*netease.Stream, error) {
	at := bytes.LastIndex(out, []byte(resultMarker))
	if at < 0 {
		return nil, ErrUnavailable
	}
	line := bytes.SplitN(out[at+len(resultMarker):], []byte("\n"), 2)[0]
	var r struct {
		OK      bool   `json:"ok"`
		URL     string `json:"url"`
		Source  string `json:"source"`
		Size    int64  `json:"size"`
		Bitrate int64  `json:"bitrate"`
	}
	if json.Unmarshal(line, &r) != nil || !r.OK {
		return nil, ErrUnavailable
	}
	u, err := url.Parse(r.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
		return nil, ErrUnavailable
	}
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(u.Path), "."))
	switch ext {
	case "mp3", "flac", "m4a", "aac", "wav":
	default:
		ext = "mp3"
	}
	if r.Size < 0 {
		return nil, ErrUnavailable
	}
	level := "standard"
	if ext == "flac" || ext == "wav" {
		level = "lossless"
	} else if r.Bitrate >= 256000 {
		level = "exhigh"
	} else if r.Bitrate >= 192000 {
		level = "higher"
	}
	source := strings.TrimSpace(r.Source)
	if source == "" {
		source = "unblock"
	}
	return &netease.Stream{URL: r.URL, Size: r.Size, Type: ext, Level: level, Source: source}, nil
}
