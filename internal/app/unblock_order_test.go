package app

import (
	"reflect"
	"testing"

	"netease-music-mygo/internal/netease"
	"netease-music-mygo/internal/unblock"
)

func TestUnblockPriorityReorderingKeepsSelections(t *testing.T) {
	a := &app{settings: defaultSettings()}
	a.unblockState = &unblockState{runner: unblock.Runner{Executable: "/nonexistent/helper"}}
	a.moveUnblockSource("pyncmd", 0)
	want := []string{"pyncmd", "kugou", "bodian", "kuwo"}
	if !reflect.DeepEqual(a.settings.UnblockSources, want) {
		t.Fatalf("reordered sources = %v, want %v", a.settings.UnblockSources, want)
	}
	if got := a.unblockState.config.Load().sources; !reflect.DeepEqual(got, want) {
		t.Fatalf("resolver got %v, want %v", got, want)
	}
	a.setUnblockSource("bodian", false)
	want = []string{"pyncmd", "kugou", "kuwo"}
	if !reflect.DeepEqual(a.settings.UnblockSources, want) {
		t.Fatalf("disabling must not reset priority: %v", a.settings.UnblockSources)
	}
	a.setUnblockSource("bodian", true)
	want = []string{"pyncmd", "kugou", "kuwo", "bodian"}
	if !reflect.DeepEqual(a.settings.UnblockSources, want) {
		t.Fatalf("re-enabling source must append: %v", a.settings.UnblockSources)
	}
}

func TestUnblockMatchModePublishedImmediately(t *testing.T) {
	a := &app{settings: defaultSettings()}
	a.unblockState = &unblockState{runner: unblock.Runner{Executable: "/nonexistent/helper"}}
	a.settings.UnblockMode = "ordered"
	a.applyUnblockSettings()
	if got := a.unblockState.config.Load().mode; got != "ordered" {
		t.Fatalf("mode = %q", got)
	}
	a.settings.UnblockMode = "quality"
	a.applyUnblockSettings()
	if got := a.unblockState.config.Load().mode; got != "quality" {
		t.Fatalf("quality mode = %q", got)
	}
}

func TestQueueGreySongUsesAudioFallbackWhenEnabled(t *testing.T) {
	a := &app{settings: defaultSettings(), unblockState: &unblockState{}}
	tr := netease.Track{ID: 42, Name: "Unavailable", Fee: 1}
	if tr.Playable() {
		t.Fatal("fixture must be a grey song")
	}
	if !a.queueSongPlayable(&tr) {
		t.Fatal("grey song should be clickable with UNM enabled")
	}
	a.settings.UnblockEnabled = false
	if a.queueSongPlayable(&tr) {
		t.Fatal("grey song clickable after disabling fallback")
	}
	a.settings.UnblockEnabled = true
	a.unblockState = nil
	if a.queueSongPlayable(&tr) {
		t.Fatal("grey song clickable without bundled helper")
	}
}
