// Command unm-verify checks the signed MyGo update archives against the
// public key that is embedded into Cloudy before releasing them.
package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type manifestFile struct {
	Version    string `json:"version"`
	URL        string `json:"url"`
	Size       int64  `json:"size"`
	Signature  string `json:"signature"`
	Signature2 string `json:"signature2,omitempty"`
	Notes      string `json:"notes,omitempty"`
	Date       string `json:"date,omitempty"`
}

type appConfig struct {
	Identifier string `json:"identifier"`
	Version    string `json:"version"`
	Updates    struct {
		PublicKey string `json:"publicKey"`
		GitHub    string `json:"github"`
		TagPrefix string `json:"tagPrefix"`
	} `json:"updates"`
}

func verifyManifest(public ed25519.PublicKey, manifestPath, archivePath, version, expectedURL string) error {
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return fmt.Errorf("read manifest: %w", err)
	}
	var m manifestFile
	if err := json.Unmarshal(data, &m); err != nil {
		return fmt.Errorf("parse manifest: %w", err)
	}
	if m.Version != version || m.URL != expectedURL {
		return fmt.Errorf("unexpected manifest version/URL: %q / %q", m.Version, m.URL)
	}
	f, err := os.Open(archivePath)
	if err != nil {
		return fmt.Errorf("open archive: %w", err)
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return fmt.Errorf("hash archive: %w", err)
	}
	if n <= 0 || n != m.Size {
		return fmt.Errorf("archive size %d does not match manifest size %d", n, m.Size)
	}
	sig, err := base64.StdEncoding.DecodeString(m.Signature)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return errors.New("invalid Ed25519 signature encoding")
	}
	if !ed25519.Verify(public, h.Sum(nil), sig) {
		return errors.New("signature does not match app public key and archive digest")
	}
	return nil
}

func verifyContext(public ed25519.PublicKey, path, archive, identifier, target, version string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var m manifestFile
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	digest, _, err := hashArchive(archive)
	if err != nil {
		return err
	}
	sig, err := base64.StdEncoding.DecodeString(m.Signature2)
	if err != nil || !ed25519.Verify(public, fileStatement(identifier, target, version, digest), sig) {
		return errors.New("signature2 does not bind this archive to the expected app, platform and version")
	}
	return nil
}

func run(configPath, assetsDir, repository string) error {
	b, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}
	var cfg appConfig
	if err := json.Unmarshal(b, &cfg); err != nil {
		return err
	}
	if repository != cfg.Updates.GitHub || repository == "" {
		return fmt.Errorf("release repository %q does not match app update repository %q", repository, cfg.Updates.GitHub)
	}
	if cfg.Updates.TagPrefix != "unm-v" || cfg.Version == "" {
		return errors.New("expected fork-only signed release tag and version")
	}
	raw, err := base64.StdEncoding.DecodeString(cfg.Updates.PublicKey)
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return errors.New("invalid configured public key")
	}
	for _, target := range []string{"windows-amd64", "linux-amd64"} {
		archiveName := fmt.Sprintf("cloudy-%s-%s.tar.gz", cfg.Version, target)
		archivePath := filepath.Join(assetsDir, archiveName)
		manifestPath := filepath.Join(assetsDir, "update-"+target+".json")
		modern := cfg.Identifier != ""
		if modern {
			manifestPath = filepath.Join(assetsDir, newManifestName(target))
		}
		url := fmt.Sprintf("https://github.com/%s/releases/download/%s%s/%s", repository, cfg.Updates.TagPrefix, cfg.Version, archiveName)
		if err := verifyManifest(ed25519.PublicKey(raw), manifestPath, archivePath, cfg.Version, url); err != nil {
			return fmt.Errorf("%s update verification failed: %w", target, err)
		}
		if modern {
			if err := verifyContext(ed25519.PublicKey(raw), manifestPath, archivePath, cfg.Identifier, target, cfg.Version); err != nil {
				return err
			}
		}
		fmt.Printf("%s archive: size, source and Ed25519 signature verified\n", target)
	}
	return nil
}

func verifyLegacyLinux(configPath, assetsDir, repository string) error {
	b, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}
	var cfg appConfig
	if err := json.Unmarshal(b, &cfg); err != nil {
		return err
	}
	if cfg.Updates.GitHub != repository || cfg.Updates.TagPrefix != "unm-v" || cfg.Version != "1.5.2" {
		return errors.New("unexpected Linux compatibility release")
	}
	raw, err := base64.StdEncoding.DecodeString(cfg.Updates.PublicKey)
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return errors.New("invalid compatibility public key")
	}
	name := "cloudy-1.5.2-linux-amd64.tar.gz"
	return verifyManifest(ed25519.PublicKey(raw), filepath.Join(assetsDir, "update-linux-amd64.json"), filepath.Join(assetsDir, name), "1.5.2",
		fmt.Sprintf("https://github.com/%s/releases/download/unm-v1.5.2/%s", repository, name))
}

func main() {
	config := flag.String("config", "mygo.json", "the app's update configuration")
	assets := flag.String("assets", "release-assets", "directory containing signed update files")
	repository := flag.String("repository", "", "GitHub owner/repo publishing the release")
	sign := flag.Bool("sign", false, "sign prebuilt archives using the fork key from the environment")
	legacy := flag.Bool("legacy-linux", false, "verify only the retained GTK3 Linux release manifest and archive")
	notes := flag.String("notes", "", "UTF-8 release notes for a new manifest")
	flag.Parse()
	var err error
	if *sign {
		var b, n []byte
		var cfg appConfig
		if b, err = os.ReadFile(*config); err == nil {
			err = json.Unmarshal(b, &cfg)
		}
		if err == nil {
			n, err = os.ReadFile(*notes)
		}
		if err == nil {
			err = signUpdates(cfg, *assets, *repository, string(n), os.Getenv("MYGO_UPDATER_PRIVATE_KEY"))
		}
	} else if *legacy {
		err = verifyLegacyLinux(*config, *assets, *repository)
	} else {
		err = run(*config, *assets, *repository)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
