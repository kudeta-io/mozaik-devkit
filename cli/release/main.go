// Command release builds the mozaik CLI for every supported OS and CPU from one source
// revision, with the kit embedded, a SHA256SUMS file and one provenance file per binary.
//
//	go run ./cli/release [--output DIR] [--targets os/arch,...] [--host] [--allow-dirty]
//	go run ./cli/release --publish DIR [--repository owner/name] [--target COMMIT]
//	go run ./cli/release --version 1.4.0-main.42 --output DIR   (a platform release)
//
// Run it from the devkit folder. Builds are reproducible: the same sources and Go
// toolchain (pinned in go.mod) give the same bytes on any machine.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"

	"github.com/kudeta-io/mozaik-devkit/cli/internal/kit"
	"github.com/kudeta-io/mozaik-devkit/cli/internal/ojson"
)

// releaseVersion is a platform release version: x.y.z, x.y.z-rc.N or x.y.z-main.N.
var releaseVersion = regexp.MustCompile(`^\d+\.\d+\.\d+(-[0-9A-Za-z]+(\.[0-9A-Za-z]+)*)?$`)

var all = []string{"darwin/arm64", "darwin/amd64", "linux/arm64", "linux/amd64", "windows/arm64", "windows/amd64"}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "release: "+err.Error())
		os.Exit(1)
	}
}

func run() error {
	output := flag.String("output", ".local/cli-dist", "Folder for the binaries")
	targets := flag.String("targets", strings.Join(all, ","), "Comma-separated os/arch list")
	host := flag.Bool("host", false, "Build only for this machine")
	allowDirty := flag.Bool("allow-dirty", false, "Build from uncommitted sources (local tests only)")
	// The Studio workspace installs the kit of its validator, so its binary carries none and
	// changes only with the CLI's code.
	noKit := flag.Bool("no-kit", false, "Embed no kit (for the Studio workspace image)")
	publishDir := flag.String("publish", "", "Publish the verified binaries of this folder as a GitHub prerelease")
	repository := flag.String("repository", "kudeta-io/mozaik-devkit", "Distribution repository (with --publish)")
	target := flag.String("target", "", "Distribution repository commit (with --publish)")
	// The platform release (scripts/release) builds the CLI of every main build and tag under its
	// own version, which the binaries report and are named after, instead of the devkit version.
	platform := flag.String("version", "", "Platform release version the binaries report (default: the devkit version)")
	flag.Parse()
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(root, "cli/main.go")); err != nil {
		return errors.New("run from the devkit folder")
	}
	var version struct{ Version string }
	if data, err := os.ReadFile(filepath.Join(root, "cli/cli_version.json")); err != nil {
		return err
	} else if err := json.Unmarshal(data, &version); err != nil {
		return err
	}
	if *publishDir != "" {
		if *platform != "" {
			return errors.New("--publish releases the devkit version; platform releases are published by scripts/release")
		}
		return publish(*publishDir, *repository, *target, version.Version)
	}
	devkitVersion := version.Version
	ldflags := "-s -w -buildid="
	if *platform != "" {
		if !releaseVersion.MatchString(*platform) {
			return errors.New("--version must look like 1.2.3, 1.2.3-rc.1 or 1.2.3-main.4: " + *platform)
		}
		version.Version = *platform
		ldflags += " -X main.releaseVersion=" + *platform
	}
	contracts, contractPaths, identity, err := contractsOf(root)
	if err != nil {
		return err
	}
	revision, dirty := sourceState(root, contractPaths)
	if dirty == "true" && !*allowDirty {
		return errors.New("commit the devkit and contracts first; --allow-dirty is for local tests only")
	}
	list := strings.Split(*targets, ",")
	if *host {
		list = []string{runtime.GOOS + "/" + runtime.GOARCH}
	}
	bundle := filepath.Join(root, "cli/internal/kit/bundle")
	documentation := ""
	clean(bundle)
	defer clean(bundle)
	if !*noKit {
		if documentation, err = stage(root, contracts, identity, bundle); err != nil {
			return err
		}
	}
	out, err := filepath.Abs(*output)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	toolchain, err := goOutput(root, nil, "env", "GOVERSION")
	if err != nil {
		return err
	}
	var sums []string
	for _, target := range list {
		goos, goarch, ok := strings.Cut(strings.TrimSpace(target), "/")
		if !ok {
			return errors.New("targets are os/arch: " + target)
		}
		name := fmt.Sprintf("mozaik-%s-%s-%s", version.Version, goos, goarch)
		if goos == "windows" {
			name += ".exe"
		}
		binary := filepath.Join(out, name)
		env := []string{"CGO_ENABLED=0", "GOOS=" + goos, "GOARCH=" + goarch, "GOFLAGS=-mod=readonly"}
		if _, err := goOutput(root, env, "build", "-trimpath", "-buildvcs=false", "-ldflags="+ldflags,
			"-o", binary, "./cli"); err != nil {
			return fmt.Errorf("%s: %w", target, err)
		}
		data, err := os.ReadFile(binary)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		digest := hex.EncodeToString(sum[:])
		sums = append(sums, digest+"  "+name)
		dependencies, err := modules(root, binary)
		if err != nil {
			return err
		}
		provenance := ojson.O("version", version.Version, "devkitVersion", devkitVersion, "platform", goos, "architecture", goarch,
			"sha256", digest, "sourceRevision", revision, "dirty", dirty == "true",
			"contracts", contractsOrNil(*noKit, identity), "documentationSha256", nilIfEmpty(documentation), "go", strings.TrimSpace(toolchain), "modules", dependencies)
		data, err = ojson.Indented(provenance)
		if err != nil {
			return err
		}
		if err := os.WriteFile(binary+".json", data, 0o644); err != nil {
			return err
		}
		fmt.Println(binary)
	}
	sort.Slice(sums, func(i, j int) bool { return sums[i][66:] < sums[j][66:] })
	return os.WriteFile(filepath.Join(out, "SHA256SUMS"), []byte(strings.Join(sums, "\n")+"\n"), 0o644)
}

func contractsOrNil(noKit bool, id kit.Identity) any {
	if noKit {
		return nil
	}
	return ojson.O("version", id.Version, "contentSha256", id.ContentSha256)
}

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// contractsOf finds the contracts: ./contracts in an exported devkit, else the monorepo's
// sources (kit.Monorepo), whose identity the contracts build computes. It also returns the
// paths whose changes make the sources dirty.
func contractsOf(root string) (fs.FS, []string, kit.Identity, error) {
	var id kit.Identity
	bundled := filepath.Join(root, "contracts")
	if data, err := os.ReadFile(filepath.Join(bundled, "contracts.json")); err == nil {
		return os.DirFS(bundled), []string{bundled}, id, json.Unmarshal(data, &id)
	}
	source, err := kit.FromDir(root)
	if err != nil {
		return nil, nil, id, err
	}
	var paths []string
	for _, m := range kit.Monorepo {
		paths = append(paths, filepath.Join(filepath.Dir(root), filepath.FromSlash(m.Source)))
	}
	python := os.Getenv("PYTHON")
	if python == "" {
		python = "python3"
	}
	cmd := exec.Command(python, filepath.Join(root, "tools/build.py"), "--contracts-identity")
	cmd.Stderr = os.Stderr
	data, err := cmd.Output()
	if err != nil {
		return nil, nil, id, fmt.Errorf("computing the contracts identity: %w", err)
	}
	return source.Contracts, paths, id, json.Unmarshal(data, &id)
}

// sourceState is the commit and whether the sources differ from it ("unknown" outside git).
func sourceState(root string, contracts []string) (string, string) {
	revision, err := exec.Command("git", "-C", root, "rev-parse", "HEAD").Output()
	if err != nil {
		return "unknown", "unknown"
	}
	args := append([]string{"-C", root, "status", "--porcelain", "--", root}, contracts...)
	status, err := exec.Command("git", args...).Output()
	if err != nil {
		return strings.TrimSpace(string(revision)), "unknown"
	}
	return strings.TrimSpace(string(revision)), fmt.Sprint(len(bytes.TrimSpace(status)) > 0)
}

// stage writes the kit the binary embeds: the documentation (skills linking {{KIT}}), the
// contracts' schemas, app SDK and identity, and kit.json. It returns the documentation digest.
func stage(root string, contracts fs.FS, identity kit.Identity, bundle string) (string, error) {
	source := &kit.Kit{Docs: os.DirFS(root), Contracts: contracts}
	docs, err := source.DocumentationFiles()
	if err != nil {
		return "", err
	}
	schemas, err := source.Schemas()
	if err != nil {
		return "", err
	}
	files := map[string][]byte{}
	for name, data := range docs {
		files[strings.TrimPrefix(name, "authoring/")] = data
	}
	for name, data := range schemas {
		files["contracts/schema/"+name] = data
	}
	sdk, err := source.SDK()
	if err != nil {
		return "", err
	}
	for name, data := range sdk {
		files["contracts/"+name] = data
	}
	if files["contracts/module-schemas.json"], err = fs.ReadFile(contracts, "module-schemas.json"); err != nil {
		return "", err
	}
	identityJSON := ojson.O("version", identity.Version, "contentSha256", identity.ContentSha256)
	if files["contracts/contracts.json"], err = ojson.Indented(identityJSON); err != nil {
		return "", err
	}
	documentation := kit.Digest(docs)
	if files["kit.json"], err = ojson.Indented(ojson.O("contracts", identityJSON, "documentationSha256", documentation)); err != nil {
		return "", err
	}
	for name, data := range files {
		p := filepath.Join(bundle, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			return "", err
		}
	}
	return documentation, nil
}

// clean empties the staged kit, keeping the placeholder the embed directive needs.
func clean(bundle string) {
	entries, _ := os.ReadDir(bundle)
	for _, e := range entries {
		if e.Name() != ".keep" {
			os.RemoveAll(filepath.Join(bundle, e.Name()))
		}
	}
}

func goOutput(dir string, env []string, args ...string) (string, error) {
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	cmd.Stderr = os.Stderr
	data, err := cmd.Output()
	return string(data), err
}

// modules lists the modules compiled into a binary, with their checksums.
func modules(dir, binary string) ([]any, error) {
	text, err := goOutput(dir, nil, "version", "-m", binary)
	if err != nil {
		return nil, err
	}
	var list []any
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 3 && fields[0] == "dep" {
			entry := ojson.O("path", fields[1], "version", fields[2])
			if len(fields) >= 4 {
				entry.Set("sum", fields[3])
			}
			list = append(list, entry)
		}
	}
	return list, nil
}
