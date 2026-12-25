package unblock

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/nya-owo/cloudy/internal/music"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

var ErrUnavailable = errors.New("unblock: no alternative audio source")

const resultMarker = "CLOUDY_UNM_RESULT="

var defaultSources = []string{"kugou", "bodian", "kuwo", "pyncmd"}

type Runner struct {
	Executable string
	Sources    []string
	Mode       string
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

// trackID admits only regular NetEase songs whose ID survives the numeric
// bridge to JavaScript without loss. Plugin IDs may coincide with NetEase IDs.
func trackID(t *music.Track) uint64 {
	if t == nil || t.Source != music.NetEase || t.IsEpisode() || t.LocalPath != "" || strings.TrimSpace(t.Name) == "" {
		return 0
	}
	id, err := strconv.ParseUint(t.ID, 10, 53)
	if err != nil || strconv.FormatUint(id, 10) != t.ID {
		return 0
	}
	return id
}

func Eligible(t *music.Track) bool { return trackID(t) != 0 }

// Resolve invokes only the companion installed beside Cloudy. It does not
// alter global HTTP proxy settings or require a running background service.
func (r Runner) Resolve(ctx context.Context, t music.Track, _ string) (*music.Stream, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	id := trackID(&t)
	if id == 0 || r.Executable == "" {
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
	payload := map[string]any{"id": id, "name": t.Name, "duration": t.Duration,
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
	cmd.Env = matchEnv(os.Environ(), r.Mode)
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
	return &info.Stream, nil
}

// matchEnv scopes UNM's matching mode to the helper process, without
// modifying the application's environment or any external proxy.
func matchEnv(base []string, mode string) []string {
	result := make([]string, 0, len(base)+1)
	for _, entry := range base {
		key, _, _ := strings.Cut(entry, "=")
		if strings.EqualFold(key, "FOLLOW_SOURCE_ORDER") || strings.EqualFold(key, "SELECT_MAX_BR") {
			continue
		}
		result = append(result, entry)
	}
	switch mode {
	case "ordered":
		result = append(result, "FOLLOW_SOURCE_ORDER=1")
	case "quality":
		result = append(result, "SELECT_MAX_BR=1")
	}
	return result
}

type decoded struct {
	music.Stream
	Source string
}

func decodeResult(out []byte) (*decoded, error) {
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
	return &decoded{Stream: music.Stream{URL: r.URL, Size: r.Size, Type: ext, Quality: level}, Source: source}, nil
}
