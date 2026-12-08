package app

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"regexp"
	"testing"
)

// Fork builds must never point their update checker at upstream releases.
func TestUNMForkOwnsSignedUpdateFeed(t *testing.T) {
	data, err := os.ReadFile("../../mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Version string `json:"version"`
		Updates struct {
			GitHub    string `json:"github"`
			TagPrefix string `json:"tagPrefix"`
			PublicKey string `json:"publicKey"`
		} `json:"updates"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Updates.GitHub != "handsomelong922/cloudy" {
		t.Fatalf("fork updater unexpectedly points to %q", cfg.Updates.GitHub)
	}
	if cfg.Updates.TagPrefix != "unm-v" {
		t.Fatalf("fork updater must use its own signed release tags: %q", cfg.Updates.TagPrefix)
	}
	pub, err := base64.StdEncoding.DecodeString(cfg.Updates.PublicKey)
	if err != nil || len(pub) != 32 {
		t.Fatal("fork updater has invalid Ed25519 verification key")
	}
	if !regexp.MustCompile(`^[0-9]+\\.[0-9]+\\.[0-9]+(?:-[A-Za-z0-9.-]+)?package app

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"regexp"
	"testing"
)

// Fork builds must never point their update checker at upstream releases.
func TestUNMForkOwnsSignedUpdateFeed(t *testing.T) {
	data, err := os.ReadFile("../../mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Version string `json:"version"`
		Updates struct {
			GitHub    string `json:"github"`
			TagPrefix string `json:"tagPrefix"`
			PublicKey string `json:"publicKey"`
		} `json:"updates"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Updates.GitHub != "handsomelong922/cloudy" {
		t.Fatalf("fork updater unexpectedly points to %q", cfg.Updates.GitHub)
	}
	if cfg.Updates.TagPrefix != "unm-v" {
		t.Fatalf("fork updater must use its own signed release tags: %q", cfg.Updates.TagPrefix)
	}
	pub, err := base64.StdEncoding.DecodeString(cfg.Updates.PublicKey)
	if err != nil || len(pub) != 32 {
		t.Fatal("fork updater has invalid Ed25519 verification key")
	}
).MatchString(cfg.Version) {
		t.Fatalf("fork releases require a semantic version, got %q", cfg.Version)
	}
}
