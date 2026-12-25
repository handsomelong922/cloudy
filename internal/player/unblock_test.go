package player

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/nya-owo/cloudy/internal/music"
)

// The bottom queue calls Jump. A grey entry must try its own source first,
// play a successful alternative, and never occupy the original cache slot.
func TestUNMQueueAndCacheIsolation(t *testing.T) {
	quietNavigation(t)
	st := retryAudio(t)
	track := music.Track{Source: music.NetEase, ID: "34", Name: "Grey", Duration: 5000, Unavailable: true}
	p, ch := navigationPlayer(t, []music.Track{{Source: music.NetEase, ID: "1"}, track})
	p.Cache = NewCache(t.TempDir(), 1<<30)
	var asked, resolved int
	songURL = func(ctx context.Context, id int64, level string) (*Stream, error) {
		asked++
		if id != 34 || level != "exhigh" {
			t.Errorf("asked for %d, %s", id, level)
		}
		if asked == 1 {
			return nil, music.ErrUnavailable
		}
		return nil, music.ErrNoStream
	}
	p.ResolveAudio = func(ctx context.Context, got music.Track, level string) (*music.Stream, error) {
		resolved++
		if got.Ref() != track.Ref() || level != "exhigh" || resolved != asked {
			t.Errorf("unexpected lookup: %s at %s (%d/%d)", got.Ref(), level, resolved, asked)
		}
		return &music.Stream{URL: st.URL, Size: st.Size, Type: st.Type, Quality: level}, nil
	}
	var previous string
	for range 2 {
		p.Jump(1)
		finishNavigation(t, p, ch)
		if p.Current().Ref() != track.Ref() || !p.Ready() || !p.Playing() || p.info == nil || p.info.alternativeKey == "" {
			t.Fatalf("grey song did not play: %v, %q", p.Current(), p.Err())
		}
		key := recordingName(track, p.info)
		if key == previous || key == cacheName(track) || p.loudKeys != [2]string{} {
			t.Fatalf("analysis keys not private: %q, %v", key, p.loudKeys)
		}
		previous = key
		dl, _ := p.stream.source()
		if n := dl.waitFor(1 << 40); n != st.Size || dl.keep != nil || p.Cache.Size() != 0 {
			t.Fatalf("fallback download: %d bytes, cache: %d", n, p.Cache.Size())
		}
		// Seed a distinct waveform for each recording; Wave must read the active one.
		p.waves = map[string]*waveform{loudKey(track, ""): {filled: 9}, key: {filled: 3}}
		if _, n := p.Wave(); n != 3 {
			t.Fatalf("wrong waveform (%d)", n)
		}
	}
	// Existing numeric NetEase files still win, even when marked unavailable.
	cacheNavigationTrack(t, p, 34)
	info, s, err := p.open(track, "standard")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if info.alternativeKey != "" || info.Level != "exhigh" || asked != 2 || resolved != 2 {
		t.Fatalf("missed legacy cache hit: %+v, asked %d / resolved %d", info, asked, resolved)
	}
}

func TestUNMOnlyForMissingNetEaseSongs(t *testing.T) {
	quietNavigation(t)
	track := music.Track{Source: music.NetEase, ID: "34", Name: "Song"}
	other, episode := track, track
	other.Source = "other"
	episode.EpisodeID = "42"
	p := &Player{Media: testMedia{}}
	calls := 0
	p.ResolveAudio = func(context.Context, music.Track, string) (*music.Stream, error) {
		calls++
		return nil, errors.New("no match")
	}
	for _, test := range []struct {
		track music.Track
		err   error
		want  int
	}{
		{track, nil, 0}, {track, context.DeadlineExceeded, 0}, {track, music.ErrSignIn, 0},
		{track, music.ErrNoSource, 0}, {other, nil, 0}, {other, music.ErrUnavailable, 0}, {other, music.ErrNoStream, 0},
		{episode, music.ErrUnavailable, 0}, {track, music.ErrUnavailable, 1}, {track, music.ErrNoStream, 1},
		{track, music.ErrNoCopyright, 1}, {track, music.ErrSetup, 0}, {track, music.ErrRateLimited, 0},
	} {
		calls = 0
		songURL = func(context.Context, int64, string) (*Stream, error) {
			return &Stream{URL: "https://audio.test/official"}, test.err
		}
		info, err := p.playbackStream(context.Background(), test.track, "standard")
		if !errors.Is(err, test.err) || calls != test.want || (err == nil && (info.URL != "https://audio.test/official" || info.alternativeKey != "")) {
			t.Fatalf("%v, %v: err=%v, calls=%d", test.track.Key(), test.err, err, calls)
		}
	}
	if loudKey(track, "") == loudKey(other, "") || cacheName(track) == cacheName(other) {
		t.Fatal("another source shares the NetEase cache")
	}
}

// An old resolver returning after Jump, or its already posted retry, must
// not take over a different source's song of the very same ID.
func TestUNMSelectionCancelsLookupAndRetry(t *testing.T) {
	for _, test := range []string{"lookup", "retry"} {
		t.Run(test, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				quietNavigation(t)
				track := music.Track{Source: music.NetEase, ID: "34", Name: "Grey", Unavailable: true}
				other := track
				other.Source, other.Unavailable = "other", false
				p, ch := navigationPlayer(t, []music.Track{track, other})
				songURL = func(context.Context, int64, string) (*Stream, error) { return nil, music.ErrNoStream }
				var old context.Context
				calls := 0
				p.ResolveAudio = func(ctx context.Context, t music.Track, level string) (*music.Stream, error) {
					calls++
					old = ctx
					if test == "lookup" {
						<-ctx.Done()
						return &music.Stream{URL: "https://audio.test/stale"}, nil
					}
					return nil, errors.New("no match")
				}
				p.Jump(0)
				settleRetries(ch)
				if calls != 1 {
					t.Fatalf("initial lookups: %d", calls)
				}
				if test == "retry" {
					time.Sleep(500 * time.Millisecond)
					synctest.Wait()
				}
				p.Jump(1)
				settleRetries(ch)
				time.Sleep(time.Second)
				settleRetries(ch)
				if old.Err() != context.Canceled || calls != 1 || p.Current().Ref() != other.Ref() || !p.Loading() {
					t.Fatalf("selection changed: %v, canceled=%v, lookups=%d", p.Current(), old.Err(), calls)
				}
			})
		})
	}
}
