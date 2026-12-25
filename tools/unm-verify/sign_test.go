package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSignForkUpdatesAndRejectWrongContext(t *testing.T) {
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	const repo = "handsomelong922/cloudy"
	cfg := appConfig{Identifier: "io.github.nya-owo.cloud-nya", Version: "1.5.5"}
	cfg.Updates.GitHub = repo
	cfg.Updates.TagPrefix = "unm-v"
	cfg.Updates.PublicKey = base64.StdEncoding.EncodeToString(pub)
	dir := t.TempDir()
	config := filepath.Join(dir, "mygo.json")
	b, _ := json.Marshal(cfg)
	if err := os.WriteFile(config, b, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"windows-amd64", "linux-amd64"} {
		if err := os.WriteFile(filepath.Join(dir, "cloudy-1.5.5-"+target+".tar.gz"), []byte("synthetic "+target), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := signUpdates(cfg, dir, repo, "test notes", "invalid"); err == nil {
		t.Fatal("accepted an invalid key")
	}
	if err := signUpdates(cfg, dir, repo, "test notes", base64.StdEncoding.EncodeToString(key)); err != nil {
		t.Fatal(err)
	}
	if err := run(config, dir, repo); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "update-linux-amd64.json")); !os.IsNotExist(err) {
		t.Fatal("GTK 4 signer produced a legacy Linux feed")
	}
	m := filepath.Join(dir, newManifestName("linux-amd64"))
	a := filepath.Join(dir, "cloudy-1.5.5-linux-amd64.tar.gz")
	if err := verifyContext(pub, m, a, cfg.Identifier, "windows-amd64", cfg.Version); err == nil {
		t.Fatal("expected signature2 to reject a different platform")
	}
	if err := os.WriteFile(a, []byte("synthetic linux-ARM64"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run(config, dir, repo); err == nil {
		t.Fatal("expected archive tampering to fail verification")
	}
}
