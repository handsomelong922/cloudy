package unblock

import (
	"context"
	"errors"
	"netease-music-mygo/internal/netease"
	"testing"
)

func TestDecodeResultWithLogs(t *testing.T) {
	b := []byte("unm logging\nCLOUDY_UNM_RESULT={\"ok\":true,\"source\":\"kugou\",\"url\":\"https://example.com/test.mp3?token=x\",\"size\":1200,\"bitrate\":320000}\n")
	st, err := decodeResult(b)
	if err != nil || st.Source != "kugou" || st.Type != "mp3" || st.Level != "exhigh" || st.Size != 1200 {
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
	_, err := r.Resolve(context.Background(), netease.Track{ID: 3, Name: "A"}, "standard")
	if err == nil {
		t.Fatal("missing companion accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = r.Resolve(ctx, netease.Track{ID: 3, Name: "A"}, "standard")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled: %v", err)
	}
}
