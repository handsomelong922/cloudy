package player

import (
	"context"
	"crypto/rand"
	"errors"

	"github.com/nya-owo/cloudy/internal/music"
	"github.com/nya-owo/cloudy/internal/unblock"
)

// playbackStream gives the selected source first refusal. A network, account
// or plugin failure must not send the listener's track to another provider.
func (p *Player) playbackStream(ctx context.Context, t music.Track, level string) (*Stream, error) {
	info, err := p.streamOf(ctx, t, level)
	if err == nil || p.ResolveAudio == nil || !unblock.Eligible(&t) ||
		(!errors.Is(err, music.ErrUnavailable) && !errors.Is(err, music.ErrNoStream)) {
		return info, err
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	alt, lookupErr := p.ResolveAudio(ctx, t, level)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if lookupErr != nil || alt == nil || alt.URL == "" {
		// Keep the source's own retry and skip policy.
		return nil, err
	}
	info = streamOf(alt)
	info.alternativeKey = "unm-" + rand.Text()
	return info, nil
}

// recordingName keeps AutoMix stem files of different recordings separate.
func recordingName(t music.Track, info *Stream) string {
	if info != nil && info.alternativeKey != "" {
		return info.alternativeKey
	}
	return cacheName(t)
}
