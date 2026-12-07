package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// publish mirrors verified, immutable release assets to the distribution repository as a
// GitHub prerelease: every binary must match its provenance and SHA256SUMS, from committed
// sources. It never runs unless asked with --publish.
func publish(dir, repository, target, version string) error {
	sums, err := os.ReadFile(filepath.Join(dir, "SHA256SUMS"))
	if err != nil {
		return err
	}
	listed := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(sums)), "\n") {
		if digest, name, ok := strings.Cut(line, "  "); ok {
			listed[name] = digest
		}
	}
	provenance, _ := filepath.Glob(filepath.Join(dir, "mozaik-"+version+"-*.json"))
	assets := []string{filepath.Join(dir, "SHA256SUMS")}
	for _, p := range provenance {
		var value struct {
			Version, Sha256 string
			Dirty           bool
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		binary := strings.TrimSuffix(p, ".json")
		content, err := os.ReadFile(binary)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(content)
		digest := hex.EncodeToString(sum[:])
		if value.Dirty || value.Version != version || digest != value.Sha256 || listed[filepath.Base(binary)] != digest {
			return errors.New("refusing an unverified or dirty binary: " + binary)
		}
		assets = append(assets, binary, p)
	}
	if len(assets) == 1 || len(listed) != len(provenance) {
		return errors.New("the release folder does not match its SHA256SUMS")
	}
	args := append([]string{"release", "create", "cli-v" + version}, assets...)
	args = append(args, "--repo", repository, "--prerelease", "--title", "Mozaik CLI "+version,
		"--notes-file", "cli/cli-release-notes.md")
	if target != "" {
		args = append(args, "--target", target)
	}
	cmd := exec.Command("gh", args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}
