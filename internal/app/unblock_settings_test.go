package app

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/nya-owo/cloudy/internal/music"
	"github.com/nya-owo/cloudy/internal/unblock"
)

func TestUnblockHasEnabledDefaults(t *testing.T) {
	s := defaultSettings()
	if !s.UnblockEnabled || !reflect.DeepEqual(s.UnblockSources, []string{"kugou", "bodian", "kuwo", "pyncmd"}) {
		t.Fatalf("default UNM configuration: %#v, %#v", s.UnblockEnabled, s.UnblockSources)
	}
}

func TestUnblockSettingsApplyImmediately(t *testing.T) {
	a := &app{settings: defaultSettings()}
	a.unblockState = &unblockState{runner: unblock.Runner{Executable: "/nonexistent/unm-helper"}}
	a.applyUnblockSettings()
	cfg := a.unblockState.config.Load()
	if cfg == nil || !cfg.enabled || !reflect.DeepEqual(cfg.sources, a.settings.UnblockSources) {
		t.Fatalf("initial snapshot: %+v", cfg)
	}
	a.setUnblockSource("kuwo", false)
	cfg = a.unblockState.config.Load()
	if reflect.DeepEqual(cfg.sources, []string{"kugou", "bodian", "kuwo", "pyncmd"}) {
		t.Fatalf("removed provider still configured: %+v", cfg)
	}
	a.settings.UnblockEnabled = false
	a.applyUnblockSettings()
	if a.unblockState.config.Load().enabled {
		t.Fatal("resolver enabled after listener turned it off")
	}
	_, err := a.unblockState.Resolve(context.Background(), music.Track{Source: music.NetEase, ID: "1", Name: "song"}, "standard")
	if !errors.Is(err, unblock.ErrUnavailable) {
		t.Fatalf("disabled resolution: %v", err)
	}
}

func TestUnblockAllSourcesOffDisablesLookup(t *testing.T) {
	a := &app{settings: defaultSettings()}
	a.unblockState = &unblockState{runner: unblock.Runner{Executable: "/nonexistent/unm-helper"}}
	for _, source := range []string{"kugou", "bodian", "kuwo", "pyncmd"} {
		a.setUnblockSource(source, false)
	}
	cfg := a.unblockState.config.Load()
	if cfg.enabled || len(cfg.sources) != 0 {
		t.Fatalf("empty enabled provider list should block lookup: %+v", cfg)
	}
	_, err := a.unblockState.Resolve(context.Background(), music.Track{Source: music.NetEase, ID: "1", Name: "song"}, "standard")
	if !errors.Is(err, unblock.ErrUnavailable) {
		t.Fatalf("empty lookup should not launch helper: %v", err)
	}
}
