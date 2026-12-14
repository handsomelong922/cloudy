package player

import (
	"testing"

	"netease-music-mygo/internal/netease"
)

// A fallback recording must neither reuse nor overwrite the official song's
// gain and curve even though the two streams have the same NetEase track ID.
func TestAnalysisDoesNotCrossFallbackRecordings(t *testing.T) {
	track := netease.Track{ID: 34}
	official := &netease.Stream{}
	fallback := &netease.Stream{Source: "unm"}
	p := &Player{Loud: OpenLoudness(""), Curves: OpenCurves("")}
	wantGain := loudness{Gain: 4, Peak: .5}
	write := func(info *netease.Stream, gain loudness, curve []float32) {
		for _, key := range analysisKeys(track, info) {
			p.Loud.put(key, gain)
			p.Curves.put(key, curve)
		}
	}
	write(official, wantGain, []float32{-15})
	keys := analysisKeys(track, fallback)
	p.startGain(fallback, keys)
	if p.loudKnown || len(p.Curves.get(keys[1])) != 0 {
		t.Fatal("fallback reused the official recording's analysis")
	}
	write(fallback, loudness{Gain: -8, Peak: .7}, []float32{-30})
	keys = analysisKeys(track, official)
	p.startGain(official, keys)
	if !p.loudKnown || p.loud != wantGain {
		t.Fatalf("official gain changed: %+v", p.loud)
	}
	if curve := p.Curves.get(keys[1]); len(curve) != 1 || curve[0] != -15 {
		t.Fatalf("official curve changed: %v", curve)
	}
}
