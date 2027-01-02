package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"src.solsynth.dev/islandui/iuf/licenses"
)

func runLicenses(args []string) error {
	fs := newFlags("licenses", "[-o file] [-goos os] [-goarch arch] [dir]", `Collects open-source license texts for the Go modules compiled into the app
and writes a JSON array suitable for licenses.RegisterJSON. When "licenses"
is set in iuf.json, it is used as the default output path, and iuf build and
iuf publish run this step automatically.`)
	outPath := fs.String("o", "", "output JSON file (default: licenses from iuf.json, or licenses.json)")
	goos := fs.String("goos", "", "target GOOS for go list")
	goarch := fs.String("goarch", "", "target GOARCH for go list")
	if err := fs.Parse(args); err != nil {
		return err
	}
	dir := dirArg(fs.Args())
	mainPkg := "."
	out := *outPath
	if c, err := loadConfig(dir); err == nil {
		if c.Main != "" {
			mainPkg = c.Main
		}
		if out == "" && c.Licenses != "" {
			out = c.Licenses
		}
	}
	if out == "" {
		out = "licenses.json"
	}
	var entries []licenses.Entry
	var err error
	if *goos != "" || *goarch != "" {
		entries, err = collectModuleLicensesForPkg(dir, mainPkg, *goos, *goarch)
	} else {
		entries, err = collectModuleLicensesForTargets(dir, mainPkg, nil)
	}
	if err != nil {
		return err
	}
	if !filepath.IsAbs(out) {
		out = filepath.Join(dir, out)
	}
	changed, err := writeLicensesIfChanged(out, entries)
	if err != nil {
		return err
	}
	if changed {
		logf("wrote %d license entries to %s", len(entries), out)
	} else {
		logf("%d license entries in %s are up to date", len(entries), out)
	}
	return nil
}

// generateLicenses refreshes c.Licenses as a step of iuf build and
// iuf publish. It is a no-op when c.Licenses is empty.
func generateLicenses(c *Config, targets ...string) error {
	if c == nil || strings.TrimSpace(c.Licenses) == "" {
		return nil
	}
	t := con.start("Collecting open-source licenses")
	entries, err := collectModuleLicensesForTargets(c.root, c.Main, targets)
	if err != nil {
		t.fail()
		return err
	}
	out := c.path(c.Licenses)
	changed, err := writeLicensesIfChanged(out, entries)
	if err != nil {
		t.fail()
		return err
	}
	if changed {
		t.done(fmt.Sprintf("Wrote %d license entries to %s", len(entries), cyan(c.Licenses)))
	} else {
		t.done(fmt.Sprintf("Licenses in %s are up to date", c.Licenses))
	}
	return nil
}

type licenseTarget struct {
	goos, goarch string
}

func licenseTargetPairs(targets []string) []licenseTarget {
	if len(targets) == 0 {
		return []licenseTarget{{}}
	}
	var out []licenseTarget
	seen := map[licenseTarget]struct{}{}
	add := func(goos, goarch string) {
		lt := licenseTarget{goos: goos, goarch: goarch}
		if _, ok := seen[lt]; ok {
			return
		}
		seen[lt] = struct{}{}
		out = append(out, lt)
	}
	for _, raw := range targets {
		if isWebPlatform(raw) {
			add("js", "wasm")
			continue
		}
		switch raw {
		case "darwin/universal":
			add("darwin", "arm64")
			add("darwin", "amd64")
			continue
		case "ios", "ios/arm64":
			add("ios", "arm64")
			continue
		case "ios/simulator":
			add("ios", runtime.GOARCH)
			continue
		case "android":
			add("android", "arm64")
			continue
		}
		goos, goarch, ok := strings.Cut(raw, "/")
		if ok && goos != "" && goarch != "" {
			add(goos, goarch)
		}
	}
	if len(out) == 0 {
		return []licenseTarget{{}}
	}
	return out
}

func collectModuleLicensesForTargets(dir, mainPkg string, targets []string) ([]licenses.Entry, error) {
	pairs := licenseTargetPairs(targets)
	var merged []licenses.Entry
	for _, pair := range pairs {
		entries, err := collectModuleLicensesForPkg(dir, mainPkg, pair.goos, pair.goarch)
		if err != nil {
			return nil, err
		}
		merged = mergeLicenseEntries(merged, entries)
	}
	return merged, nil
}

func collectModuleLicenses(dir, goos, goarch string) ([]licenses.Entry, error) {
	return collectModuleLicensesForPkg(dir, ".", goos, goarch)
}

func collectModuleLicensesForPkg(dir, mainPkg, goos, goarch string) ([]licenses.Entry, error) {
	if strings.TrimSpace(mainPkg) == "" {
		mainPkg = "."
	}
	cmd := exec.Command("go", "list", "-deps",
		"-f", `{{if and .Module (not .Module.Main)}}{{.Module.Path}}`+"\t"+`{{.Module.Version}}`+"\t"+`{{.Module.Dir}}{{end}}`,
		mainPkg)
	cmd.Dir = dir
	if env := licenseListEnv(os.Environ(), goos, goarch); env != nil {
		cmd.Env = env
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return nil, fmt.Errorf("go list: %w: %s", err, msg)
		}
		return nil, fmt.Errorf("go list: %w", err)
	}

	seen := map[string]struct{}{}
	var entries []licenses.Entry
	for line := range strings.SplitSeq(stdout.String(), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) < 3 {
			continue
		}
		modPath, ver, modDir := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]), strings.TrimSpace(parts[2])
		if modPath == "" {
			continue
		}
		if _, dup := seen[modPath]; dup {
			continue
		}
		seen[modPath] = struct{}{}
		text := readModuleLicenseText(modDir)
		spdx := licenses.DetectLicense(text)
		if ver == "(devel)" {
			ver = ""
		}
		entries = append(entries, licenses.Entry{
			Name:    modPath,
			Version: ver,
			License: spdx,
			Text:    text,
			URL:     licenses.ModuleURL(modPath),
		})
	}
	return sortLicenseEntries(entries), nil
}

func licenseListEnv(base []string, goos, goarch string) []string {
	if goos == "" && goarch == "" {
		return nil
	}
	env := slices.Clone(base)
	if goos != "" {
		env = append(env, "GOOS="+goos)
	}
	if goarch != "" {
		env = append(env, "GOARCH="+goarch)
	}
	if goos == "ios" || goos == "android" {
		// Go requires external linking for mobile targets; go list -deps
		// only inspects the module graph and does not invoke the C linker.
		env = append(env, "CGO_ENABLED=1")
	}
	return env
}

func mergeLicenseEntries(base, extra []licenses.Entry) []licenses.Entry {
	byName := make(map[string]licenses.Entry, len(base)+len(extra))
	for _, e := range base {
		byName[e.Name] = e
	}
	for _, e := range extra {
		cur, ok := byName[e.Name]
		if !ok {
			byName[e.Name] = e
			continue
		}
		if cur.Version == "" && e.Version != "" {
			cur.Version = e.Version
		}
		if cur.License == "" && e.License != "" {
			cur.License = e.License
		}
		if cur.Text == "" && e.Text != "" {
			cur.Text = e.Text
		}
		if cur.URL == "" && e.URL != "" {
			cur.URL = e.URL
		}
		byName[e.Name] = cur
	}
	out := make([]licenses.Entry, 0, len(byName))
	for _, e := range byName {
		out = append(out, e)
	}
	return sortLicenseEntries(out)
}

func sortLicenseEntries(entries []licenses.Entry) []licenses.Entry {
	slices.SortFunc(entries, func(a, b licenses.Entry) int {
		if c := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); c != 0 {
			return c
		}
		return strings.Compare(a.Version, b.Version)
	})
	return entries
}

func writeLicensesIfChanged(out string, entries []licenses.Entry) (bool, error) {
	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return false, err
	}
	data = append(data, '\n')
	if existing, err := os.ReadFile(out); err == nil && bytes.Equal(existing, data) {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return false, err
	}
	if err := os.WriteFile(out, data, 0o644); err != nil {
		return false, err
	}
	return true, nil
}

func readModuleLicenseText(dir string) string {
	if dir == "" {
		return ""
	}
	dirEntries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	byLower := make(map[string]string, len(dirEntries))
	for _, de := range dirEntries {
		if de.IsDir() {
			continue
		}
		byLower[strings.ToLower(de.Name())] = de.Name()
	}
	licenseCandidates := []string{
		"license", "license.txt", "license.md",
		"licence", "licence.txt", "licence.md",
		"copying", "copying.txt", "copying.md",
		"unlicense", "unlicense.txt", "unlicense.md",
	}
	var licenseText string
	for _, cand := range licenseCandidates {
		if name, ok := byLower[cand]; ok {
			if b, err := os.ReadFile(filepath.Join(dir, name)); err == nil {
				licenseText = strings.TrimSpace(string(b))
				break
			}
		}
	}
	noticeCandidates := []string{"notice", "notice.txt", "notice.md"}
	for _, cand := range noticeCandidates {
		if name, ok := byLower[cand]; ok {
			if b, err := os.ReadFile(filepath.Join(dir, name)); err == nil {
				notice := strings.TrimSpace(string(b))
				if notice != "" {
					if licenseText != "" {
						licenseText += "\n\n---\n\n" + notice
					} else {
						licenseText = notice
					}
					break
				}
			}
		}
	}
	return licenseText
}
