package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

func fileStatement(identifier, target, version string, digest []byte) []byte {
	return fmt.Appendf(nil, "mygo-update-file-2\napp %s\nkind archive\ntarget %s\nversion %s\nfrom \nsha256 %x\n", identifier, target, version, digest)
}

func hashArchive(path string) ([]byte, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	return h.Sum(nil), n, err
}

func signUpdates(cfg appConfig, assets, repository, notes, secret string) error {
	if cfg.Identifier != "io.github.nya-owo.cloud-nya" ||
		repository != "handsomelong922/cloudy" || cfg.Updates.GitHub != repository ||
		cfg.Updates.TagPrefix != "unm-v" || !regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`).MatchString(cfg.Version) {
		return errors.New("unexpected Cloudy update identity")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(secret))
	if err != nil || len(raw) != ed25519.PrivateKeySize {
		return errors.New("missing or invalid fork signing key")
	}
	defer clear(raw)
	key := ed25519.NewKeyFromSeed(raw[:ed25519.SeedSize])
	defer clear(key)
	if base64.StdEncoding.EncodeToString(key.Public().(ed25519.PublicKey)) != cfg.Updates.PublicKey {
		return errors.New("unexpected fork signing identity")
	}
	type toWrite struct {
		path string
		data []byte
	}
	var files []toWrite
	for _, target := range []string{"windows-amd64", "linux-amd64"} {
		name := fmt.Sprintf("cloudy-%s-%s.tar.gz", cfg.Version, target)
		digest, n, err := hashArchive(filepath.Join(assets, name))
		if err != nil || n <= 0 {
			return fmt.Errorf("missing or unreadable %s archive", target)
		}
		sig := func(p []byte) string { return base64.StdEncoding.EncodeToString(ed25519.Sign(key, p)) }
		m := manifestFile{
			Version: cfg.Version, URL: fmt.Sprintf("https://github.com/%s/releases/download/unm-v%s/%s", repository, cfg.Version, name),
			Size: n, Signature: sig(digest), Signature2: sig(fileStatement(cfg.Identifier, target, cfg.Version, digest)),
			Notes: notes, Date: time.Now().UTC().Format(time.RFC3339),
		}
		b, err := json.MarshalIndent(m, "", "  ")
		if err != nil {
			return err
		}
		files = append(files, toWrite{filepath.Join(assets, newManifestName(target)), append(b, '\n')})
	}
	for _, f := range files {
		w, err := os.OpenFile(f.path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			return err
		}
		_, err = w.Write(f.data)
		if closeErr := w.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func newManifestName(target string) string {
	if target == "linux-amd64" {
		return "update-linux-amd64-gtk4.json"
	}
	return "update-" + target + ".json"
}
