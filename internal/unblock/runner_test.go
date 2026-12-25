package unblock

import (
	"context"
	"errors"
	"github.com/nya-owo/cloudy/internal/music"
	"testing"
)

func TestDecodeResultWithLogs(t *testing.T) {
	b := []byte("unm logging\nCLOUDY_UNM_RESULT={\"ok\":true,\"source\":\"kugou\",\"url\":\"https://example.com/test.mp3?token=x\",\"size\":1200,\"bitrate\":320000}\n")
	st, err := decodeResult(b)
	if err != nil || st.Source != "kugou" || st.Type != "mp3" || st.Quality != "exhigh" || st.Size != 1200 {
		t.Fatalf("stream: %+v, err: %v", st, err)
	}
}

func TestDecodeResultRejectsInvalidAudio(t *testing.T) {
	for _, raw := range []string{"", "garbage", "CLOUDY_UNM_RESULT=invalid", "CLOUDY_UNM_RESULT={\"ok\":false}", "CLOUDY_UNM_RESULT={\"ok\":true,\"url\":\"file:///etc/passwd\"}", "CLOUDY_UNM_RESULT={\"ok\":true,\"url\":\"http://u:p@example.com/a.mp3\"}"} {
		if s, err := decodeResult([]byte(raw)); s != nil || !errors.Is(err, ErrUnavailable) {
			t.Fatalf("unexpected: %v %v", s, err)
		}
	}
}

func TestMissingHelperIsNotAnAudioSource(t *testing.T) {
	r := Runner{Executable: "/nonexistent/unm-helper"}
	_, err := r.Resolve(context.Background(), music.Track{Source: music.NetEase, ID: "3", Name: "A"}, "standard")
	if err == nil {
		t.Fatal("missing companion accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = r.Resolve(ctx, music.Track{Source: music.NetEase, ID: "3", Name: "A"}, "standard")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled: %v", err)
	}
}

func TestEligibleOnlyRegularNetEaseSong(t *testing.T) {
	song := music.Track{Source: music.NetEase, ID: "42", Name: "synthetic"}
	if !Eligible(&song) || trackID(&song) != 42 {
		t.Fatal("positive NetEase ID not eligible")
	}
	if Eligible(nil) {
		t.Fatal("nil song")
	}
	for name, mut := range map[string]func(*music.Track){
		"other source":         func(t *music.Track) { t.Source = "other" },
		"no source":            func(t *music.Track) { t.Source = "" },
		"local":                func(t *music.Track) { t.LocalPath = "song.ogg" },
		"episode":              func(t *music.Track) { t.EpisodeID = "1" },
		"unsafe JavaScript ID": func(t *music.Track) { t.ID = "9007199254740992" },
		"negative":             func(t *music.Track) { t.ID = "-42" },
		"zero":                 func(t *music.Track) { t.ID = "0" },
		"opaque":               func(t *music.Track) { t.ID = "song:42" },
		"blank metadata":       func(t *music.Track) { t.Name = " " },
	} {
		other := song
		mut(&other)
		if Eligible(&other) {
			t.Errorf("%s accepted", name)
		}
		if _, err := (Runner{Executable: "/nonexistent/helper"}).Resolve(t.Context(), other, "standard"); !errors.Is(err, ErrUnavailable) {
			t.Errorf("%s should be rejected before helper: %v", name, err)
		}
	}
}
