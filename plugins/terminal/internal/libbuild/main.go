// Libbuild builds libghostty-vt for every platform IUF supports from
// Ghostty's sources at a commit, with Zig (the version Ghostty asks for),
// and writes iuf-plugin.json, which names the files and their SHA-256 for
// the CLI and the terminal package, and ghostty_themes.go, the themes that
// Ghostty ships:
//
//	go generate ./plugins/terminal
//
// With -target <goos>-<goarch> and -out <file> it builds only that
// platform into that file, leaving the manifest and themes alone: this is
// how the CLI runs it as the package's generator (iuf-plugin.json's
// "generator") for iuf dev and iuf build, and how programs that are not
// packaged apps build it when it is missing.
//
// With -themes, it only writes the themes, which needs no Zig.
//
// The files go into plugins/terminal/build, to publish as the assets of the
// release libghostty-vt-<commit>-<patches>, which iuf-plugin.json points at:
//
//	gh release create libghostty-vt-<commit>-<patches> plugins/terminal/build/* --latest=false ...
//
// macOS's libraries are linked by Apple's linker when Xcode is installed,
// which the build of Ghostty prefers, so build them on a Mac.
//
// The patches of patches/ are fixes of crashes that the commit lacks. They
// are applied, by their names' order, to a copy of the sources; <patches> is
// the start of their hash. Remove one once the commit has its fix.
package main

import (
	"bytes"
	"crypto/sha256"
	"debug/elf"
	"embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"src.solsynth.dev/islandui/iuf/internal/nativelib"
)

// commit is the commit of Ghostty this package binds.
const commit = "befcdfd2c3a1cb24d9ec886e93c95b2b5daa7028"

// zigVersion is the Zig version Ghostty at commit asks for.
const zigVersion = "0.16.0"

//go:embed patches/*.patch
var patches embed.FS

// releaseName is the release of the libraries: another one for other
// patches, as apps find a library at its URL by its hash.
func releaseName() string {
	h := sha256.New()
	for _, p := range patchFiles() {
		h.Write(p)
	}
	return "libghostty-vt-" + commit[:12] + "-" + hex.EncodeToString(h.Sum(nil))[:8]
}

// patchFiles returns the patches in the order they apply.
func patchFiles() [][]byte {
	entries, err := patches.ReadDir("patches")
	if err != nil {
		log.Fatal(err)
	}
	var files [][]byte
	for _, e := range entries {
		data, err := patches.ReadFile("patches/" + e.Name())
		if err != nil {
			log.Fatal(err)
		}
		files = append(files, data)
	}
	return files
}

// target is a platform libghostty-vt builds for.
type target struct {
	goos, goarch, zig string
	// name is the file in apps; built is where Zig puts it.
	name, built string
}

var targets = []target{
	{"darwin", "arm64", "aarch64-macos", "libghostty-vt.dylib", "lib/libghostty-vt.dylib"},
	{"darwin", "amd64", "x86_64-macos", "libghostty-vt.dylib", "lib/libghostty-vt.dylib"},
	// The glibc of Debian 10 and Ubuntu 20.04, and later.
	{"linux", "amd64", "x86_64-linux-gnu.2.28", "libghostty-vt.so", "lib/libghostty-vt.so"},
	{"linux", "arm64", "aarch64-linux-gnu.2.28", "libghostty-vt.so", "lib/libghostty-vt.so"},
	{"windows", "amd64", "x86_64-windows-gnu", "ghostty-vt.dll", "bin/ghostty-vt.dll"},
	{"windows", "arm64", "aarch64-windows-gnu", "ghostty-vt.dll", "bin/ghostty-vt.dll"},
	{"android", "arm64", "aarch64-linux-android", "libghostty-vt.so", "lib/libghostty-vt.so"},
	{"android", "amd64", "x86_64-linux-android", "libghostty-vt.so", "lib/libghostty-vt.so"},
	{"ios", "arm64", "aarch64-ios", "libghostty-vt.dylib", "lib/libghostty-vt.dylib"},
	{"ios-simulator", "arm64", "aarch64-ios-simulator", "libghostty-vt.dylib", "lib/libghostty-vt.dylib"},
}

func (t target) id() string { return t.goos + "-" + t.goarch }

func main() {
	src := flag.String("src", "", "a checkout of Ghostty, at the commit (cloned into the user's cache when empty)")
	out := flag.String("out", "", "the directory of the libraries (default: build), or the file -target writes")
	release := flag.String("release", "", "the URL of the release hosting the libraries (default: https://src.solsynth.dev/islandui/iuf/releases/download/"+releaseName()+")")
	targetFlag := flag.String("target", "", "a single platform to build into -out <file>, without writing iuf-plugin.json, the cache or .iuf/native")
	themes := flag.Bool("themes", false, "only write the themes")
	flag.Parse()
	if *themes {
		writeThemes(*src)
		return
	}
	if *targetFlag != "" {
		if *out == "" {
			log.Fatal("-target needs -out <file>")
		}
		t, ok := findTarget(*targetFlag)
		if !ok {
			log.Fatalf("unknown target %q", *targetFlag)
		}
		if *src == "" {
			*src = checkout()
		}
		zig, err := zigBinary()
		if err != nil {
			log.Fatal(err)
		}
		sources, remove := patched(*src)
		defer remove()
		if err := buildTarget(sources, t, zig, *out); err != nil {
			remove()
			log.Fatal(err)
		}
		return
	}
	if *out == "" {
		*out = "build"
	}
	if *release == "" {
		*release = "https://src.solsynth.dev/islandui/iuf/releases/download/" + releaseName()
	}
	if *src == "" {
		*src = checkout()
	}
	zig, err := zigBinary()
	if err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	sources, remove := patched(*src)
	defer remove()
	pkg := packageDir()
	sourceHash, err := nativelib.PathsHash(pkg, []string{"./internal/libbuild"})
	if err != nil {
		remove()
		log.Fatal(err)
	}
	files := map[string]map[string]string{}
	for _, t := range targets {
		ext := filepath.Ext(t.name)
		asset := fmt.Sprintf("libghostty-vt-%s-%s%s", t.goos, t.goarch, ext)
		built := filepath.Join(*out, asset)
		if err := buildTarget(sources, t, zig, built); err != nil {
			remove()
			log.Fatal(err)
		}
		sum, err := fileSHA256(built)
		if err != nil {
			remove()
			log.Fatal(err)
		}
		files[t.id()] = map[string]string{
			"name":       t.name,
			"url":        *release + "/" + asset,
			"sha256":     sum,
			"sourceHash": sourceHash,
		}
		// The CLI packages a library from the user's cache when the
		// package does not build it itself, so a fresh local build goes
		// there too: iuf dev and iuf build work before a release exists.
		cached, err := nativelib.CachePath(nativelib.File{Name: t.name, SHA256: sum})
		if err != nil {
			remove()
			log.Fatal(err)
		}
		if err := installCopy(built, cached); err != nil {
			remove()
			log.Fatal(err)
		}
		if t.goos == runtime.GOOS && t.goarch == runtime.GOARCH {
			// Programs that are not packaged apps, as under go run and
			// go test, look in the module's .iuf/native.
			root, err := nativelib.ModuleRoot(pkg)
			if err != nil {
				remove()
				log.Fatal(err)
			}
			local := filepath.Join(nativelib.LocalDir(root, t.goos, t.goarch), t.name)
			if err := installCopy(built, local); err != nil {
				remove()
				log.Fatal(err)
			}
		}
	}
	manifest := map[string]any{"libraries": []any{map[string]any{
		"name":   "libghostty-vt",
		"source": "https://github.com/ghostty-org/ghostty/tree/" + commit,
		"generator": map[string]any{
			"go":      "./internal/libbuild",
			"sources": []string{"./internal/libbuild"},
		},
		"files": files,
	}}}
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		remove()
		log.Fatal(err)
	}
	manifestPath := filepath.Join(pkg, nativelib.ManifestFile)
	if err := os.WriteFile(manifestPath, append(data, '\n'), 0o644); err != nil {
		remove()
		log.Fatal(err)
	}
	log.Printf("wrote %s; publish %s as the assets of %s", manifestPath, *out, *release)
	writeThemes(*src)
}

// findTarget returns the target named id, as darwin-arm64.
func findTarget(id string) (target, bool) {
	for _, t := range targets {
		if t.id() == id {
			return t, true
		}
	}
	return target{}, false
}

// buildTarget builds libghostty-vt for t from the patched sources at src
// into dest.
func buildTarget(src string, t target, zig, dest string) error {
	prefix, err := os.MkdirTemp("", "libghostty-vt-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(prefix)
	log.Printf("building %s/%s", t.goos, t.goarch)
	if err := command(src, zig, "build", "-Demit-lib-vt", "-Dtarget="+t.zig, "-Doptimize=ReleaseFast", "-Dstrip=true", "--prefix", prefix).Run(); err != nil {
		return fmt.Errorf("building %s/%s: %w", t.goos, t.goarch, err)
	}
	built := filepath.Join(prefix, t.built)
	if t.goos == "linux" || t.goos == "android" {
		// The build keeps the debug information of ELF libraries,
		// four fifths of them.
		built = stripELF(built)
	}
	return installCopy(built, dest)
}

// packageDir returns the terminal plugin package's directory, the current
// directory under go generate, else two levels above this tool's source.
func packageDir() string {
	if wd, err := os.Getwd(); err == nil {
		if _, err := os.Stat(filepath.Join(wd, "internal", "libbuild", "main.go")); err == nil {
			return wd
		}
	}
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		log.Fatal("cannot find the terminal plugin's directory")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

// zigBinary returns the Zig binary to build Ghostty with: $ZIG, zig in
// PATH when it is new enough, or a Zig installed by mise. Ghostty at commit
// requires Zig 0.16.0 or later.
func zigBinary() (string, error) {
	var candidates []string
	if p := os.Getenv("ZIG"); p != "" {
		candidates = append(candidates, p)
	}
	if p, err := exec.LookPath("zig"); err == nil {
		candidates = append(candidates, p)
	}
	data := os.Getenv("MISE_DATA_DIR")
	if data == "" {
		if home, err := os.UserHomeDir(); err == nil {
			data = filepath.Join(home, ".local", "share", "mise")
		}
	}
	if data != "" {
		candidates = append(candidates, miseZigs(filepath.Join(data, "installs", "zig"))...)
	}
	for _, c := range candidates {
		if ok, _ := zigNewEnough(c); ok {
			return c, nil
		}
	}
	return "", fmt.Errorf("libghostty-vt needs Zig %s or later: install it, put it in PATH, or set ZIG", zigVersion)
}

// miseZigs returns the zig binaries of the Zig versions mise installed,
// newest first.
func miseZigs(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var versions []string
	for _, e := range entries {
		if e.IsDir() && parseVersion(e.Name()) != nil {
			versions = append(versions, e.Name())
		}
	}
	slices.SortFunc(versions, func(a, b string) int {
		av, bv := parseVersion(a), parseVersion(b)
		for i := range max(len(av), len(bv)) {
			var x, y int
			if i < len(av) {
				x = av[i]
			}
			if i < len(bv) {
				y = bv[i]
			}
			if x != y {
				if x < y {
					return 1
				}
				return -1
			}
		}
		return 0
	})
	exe := "zig"
	if runtime.GOOS == "windows" {
		exe = "zig.exe"
	}
	var paths []string
	for _, v := range versions {
		p := filepath.Join(dir, v, "bin", exe)
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			paths = append(paths, p)
		}
	}
	return paths
}

func zigNewEnough(path string) (bool, error) {
	out, err := exec.Command(path, "version").Output()
	if err != nil {
		return false, err
	}
	v := parseVersion(strings.TrimSpace(string(out)))
	want := parseVersion(zigVersion)
	if v == nil {
		return false, nil
	}
	for i := range max(len(v), len(want)) {
		var x, y int
		if i < len(v) {
			x = v[i]
		}
		if i < len(want) {
			y = want[i]
		}
		if x != y {
			return x > y, nil
		}
	}
	return true, nil
}

// parseVersion parses the leading numeric components of a version, as
// 0.16.0 of "0.16.0" or "0.16.0-dev.1".
func parseVersion(s string) []int {
	var parts []int
	for _, part := range strings.Split(s, ".") {
		n, digits := 0, 0
		for _, r := range part {
			if r < '0' || r > '9' {
				break
			}
			n = n*10 + int(r-'0')
			digits++
		}
		if digits == 0 {
			break
		}
		parts = append(parts, n)
		if digits != len(part) {
			break
		}
	}
	if len(parts) == 0 {
		return nil
	}
	return parts
}

// checkout returns a checkout of Ghostty at the commit in the user's
// cache, cloning or fetching it.
func checkout() string {
	cache, err := os.UserCacheDir()
	if err != nil {
		log.Fatal(err)
	}
	dir := filepath.Join(cache, "iuf", "ghostty-src")
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		run("", "git", "clone", "--filter=blob:none", "https://github.com/ghostty-org/ghostty", dir)
	} else {
		run(dir, "git", "fetch", "origin")
	}
	run(dir, "git", "checkout", "--detach", commit)
	return dir
}

// patched returns a copy of the checkout src, at the commit, with the
// patches applied, and what removes it. src stays as it is.
func patched(src string) (dir string, remove func()) {
	tmp, err := os.MkdirTemp("", "ghostty-patched-")
	if err != nil {
		log.Fatal(err)
	}
	// Resolve symlinks (macOS /var -> /private/var) so git worktree remove
	// still matches the recorded worktree path after os.RemoveAll deletes dir.
	if real, err := filepath.EvalSymlinks(tmp); err == nil {
		tmp = real
	}
	dir = filepath.Join(tmp, "src")
	// The patches have the line endings of the repository.
	run(src, "git", "-c", "core.autocrlf=false", "worktree", "add", "--detach", dir, commit)
	remove = func() {
		// First the files: Git on Windows can't delete the long paths of
		// Zig's cache.
		os.RemoveAll(tmp)
		run(src, "git", "worktree", "remove", "--force", dir)
	}
	for _, p := range patchFiles() {
		cmd := command(dir, "git", "-c", "core.autocrlf=false", "apply", "-")
		cmd.Stdin = bytes.NewReader(p)
		if err := cmd.Run(); err != nil {
			remove()
			log.Fatalf("applying a patch: %v", err)
		}
	}
	return dir, remove
}

// command is a command in dir whose output shows.
func command(dir, name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, os.Stderr, os.Stderr
	return cmd
}

func run(dir, name string, args ...string) {
	if err := command(dir, name, args...).Run(); err != nil {
		log.Fatalf("%s %s: %v", name, strings.Join(args, " "), err)
	}
}

// installCopy copies src, following links, to dst, creating dst's
// directory, and returns its SHA-256.
func installCopy(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	_, err := copyFile(src, dst)
	return err
}

// copyFile copies src, following links, to dst and returns its SHA-256.
func copyFile(src, dst string) (string, error) {
	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer in.Close()
	f, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(f, h), in); err != nil {
		f.Close()
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// fileSHA256 returns the SHA-256 of path, in hex.
func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// stripELF writes a copy of the ELF library at path without the contents
// of its debug sections, as `strip --strip-debug` would, and returns its
// path. What loading uses (the segments, and the sections in them) stays
// in place; the other sections after the segments move down, and the
// debug sections keep their headers, empty, so that no index changes.
func stripELF(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	f, err := elf.NewFile(bytes.NewReader(data))
	if err != nil {
		log.Fatal(err)
	}
	if f.Class != elf.ELFCLASS64 || f.Data != elf.ELFDATA2LSB {
		log.Fatalf("%s: not a 64-bit little-endian ELF file", path)
	}
	end := uint64(0)
	for _, p := range f.Progs {
		end = max(end, p.Off+p.Filesz)
	}
	out := append([]byte(nil), data[:end]...)
	le := binary.LittleEndian
	shoff := le.Uint64(data[0x28:])
	shentsize, shnum := uint64(le.Uint16(data[0x3a:])), uint64(le.Uint16(data[0x3c:]))
	headers := append([]byte(nil), data[shoff:shoff+shentsize*shnum]...)
	for i, s := range f.Sections {
		h := headers[uint64(i)*shentsize:]
		if s.Type == elf.SHT_NULL || s.Type == elf.SHT_NOBITS || s.Flags&elf.SHF_ALLOC != 0 || s.Offset < end {
			continue
		}
		size := s.FileSize
		if strings.HasPrefix(s.Name, ".debug") || strings.HasPrefix(s.Name, ".zdebug") {
			size = 0
		}
		align := max(s.Addralign, 1)
		for uint64(len(out))%align != 0 {
			out = append(out, 0)
		}
		le.PutUint64(h[0x18:], uint64(len(out))) // sh_offset
		le.PutUint64(h[0x20:], size)             // sh_size
		out = append(out, data[s.Offset:s.Offset+size]...)
	}
	for len(out)%8 != 0 {
		out = append(out, 0)
	}
	le.PutUint64(out[0x28:], uint64(len(out))) // e_shoff
	out = append(out, headers...)
	stripped := path + ".stripped"
	if err := os.WriteFile(stripped, out, 0o755); err != nil {
		log.Fatal(err)
	}
	return stripped
}
