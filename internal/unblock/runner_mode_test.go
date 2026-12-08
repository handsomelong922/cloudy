package unblock

import (
	"slices"
	"testing"
)

func TestMatchEnvRespectsModeAndClearsInheritedFlags(t *testing.T) {
	base := []string{"FOLLOW_SOURCE_ORDER=1", "SELECT_MAX_BR=true", "OTHER=keep"}
	fast := matchEnv(base, "fast")
	if slices.Contains(fast, "FOLLOW_SOURCE_ORDER=1") || slices.Contains(fast, "SELECT_MAX_BR=true") || !slices.Contains(fast, "OTHER=keep") {
		t.Fatalf("fast inherited provider flags: %q", fast)
	}
	ordered := matchEnv(base, "ordered")
	if !slices.Contains(ordered, "FOLLOW_SOURCE_ORDER=1") || slices.Contains(ordered, "SELECT_MAX_BR=1") {
		t.Fatalf("ordered env: %q", ordered)
	}
	quality := matchEnv(base, "quality")
	if !slices.Contains(quality, "SELECT_MAX_BR=1") || slices.Contains(quality, "FOLLOW_SOURCE_ORDER=1") {
		t.Fatalf("quality env: %q", quality)
	}
}
