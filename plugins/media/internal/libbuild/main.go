// Libbuild builds libiufmedia, the native library of IUF's media plugin:
// a decode-only FFmpeg from a pinned release with native/iuf_media.c on
// top, for every target or just this machine, and writes plugins/media/
// iuf-plugin.json, naming the files and their SHA-256 for the CLI and the
// plugin.
//
//	go generate ./plugins/media
//
// With -target <goos>-<goarch> and -out <file> it builds only that
// platform into that file, leaving the manifest, the user's cache and the
// module's .iuf/native alone: this is how the CLI runs it as the package's
// generator (iuf-plugin.json's "generator") for iuf dev and iuf build.
//
// By default it builds for this machine and puts the result into the
// module's .iuf/native/<goos>-<goarch>, where `go run` and `go test` find
// it, and into plugins/media/build for publishing. With -targets it builds
// a list of platforms (or "all"): `zig cc` builds desktop targets, Xcode
// builds the iOS ones, and the Android NDK builds the Android ones.
//
// The files of plugins/media/build go into the release named by
// -release, whose assets iuf-plugin.json points at:
//
//	gh release create <tag> plugins/media/build/* --latest=false
//
// FFmpeg's sources, a build tree and the installed libraries stay in the
// user's cache; -ffmpeg points at an FFmpeg prefix (static libraries and
// headers) instead, for a host build against one already built.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"src.solsynth.dev/islandui/iuf/internal/nativelib"
)

// ffmpegVersion is the FFmpeg release the libraries are built from, and
// ffmpegSHA256 its source tarball.
const (
	ffmpegVersion = "9.1"
	ffmpegSHA256  = "1a4d394ae63d190a526cd052eb4415c156b5c5e2df37efab41a7de0b8fde2433"
)

// release is where the published builds live; iuf-plugin.json points each
// target's file at it.
const release = "https://src.solsynth.dev/islandui/iuf/releases/download/libiufmedia-ffmpeg" + ffmpegVersion

// libraryName is the library's name to ffi.New, the CLI and the manifest.
const libraryName = "iufmedia"

// target is a platform the library builds for.
type target struct {
	goos, goarch string
	// zig is the triple `zig cc -target` takes; arch and targetOS are
	// FFmpeg's names for the platform.
	zig, arch, targetOS string
	// name is the library's file in apps.
	name string
	// configureArgs are FFmpeg's extra configure flags for the platform.
	configureArgs []string
	// platform is the target key when it differs from goos-goarch, as
	// ios-simulator-arm64.
	platform string
}

// id is the target's key in iuf-plugin.json and build directories.
func (t target) id() string {
	if t.platform != "" {
		return t.platform
	}
	return t.goos + "-" + t.goarch
}

// targets are the platforms the library builds for.
var targets = []target{
	{"darwin", "arm64", "aarch64-macos", "aarch64", "darwin", "libiufmedia.dylib", nil, ""},
	{"darwin", "amd64", "x86_64-macos", "x86_64", "darwin", "libiufmedia.dylib", nil, ""},
	{"linux", "amd64", "x86_64-linux-gnu.2.28", "x86_64", "linux", "libiufmedia.so", []string{"--disable-x86asm"}, ""},
	{"linux", "arm64", "aarch64-linux-gnu.2.28", "aarch64", "linux", "libiufmedia.so", nil, ""},
	// Zig's linker rejects the --pic-executable flag FFmpeg adds to
	// Windows links without --enable-debug, and has no standalone x86
	// assembler for FFmpeg's .asm files.
	{"windows", "amd64", "x86_64-windows-gnu", "x86_64", "mingw32", "iufmedia.dll", []string{"--enable-debug", "--disable-x86asm"}, ""},
	{"windows", "arm64", "aarch64-windows-gnu", "aarch64", "mingw32", "iufmedia.dll", []string{"--enable-debug"}, ""},
	{"ios", "arm64", "", "aarch64", "darwin", "libiufmedia.dylib", nil, "ios-arm64"},
	{"ios", "arm64", "", "aarch64", "darwin", "libiufmedia.dylib", nil, "ios-simulator-arm64"},
	{"android", "arm64", "", "aarch64", "android", "libiufmedia.so", nil, "android-arm64"},
	{"android", "amd64", "", "x86_64", "android", "libiufmedia.so", []string{"--disable-x86asm"}, "android-amd64"},
}

// The oldest versions the mobile libraries support: IUF's defaults.
const (
	iosMinVersion = "17.0"
	androidMinSdk = 26
)

// targetToolchain is the compiler and tools that build t. The commands
// include their target flags; FFmpeg's configure takes them joined in a
// shell command.
type targetToolchain struct {
	cc, cxx, ar, ranlib, nm []string
}

// command joins a tool command for FFmpeg's configure.
func (tc targetToolchain) command(cmd []string) string {
	quoted := make([]string, len(cmd))
	for i, word := range cmd {
		if word == "" || strings.ContainsAny(word, " \t\n'\"\\$`") {
			word = "'" + strings.ReplaceAll(word, "'", `'\''`) + "'"
		}
		quoted[i] = word
	}
	return strings.Join(quoted, " ")
}

// toolchainFor returns the tools that build t.
func toolchainFor(t target) (targetToolchain, error) {
	if t.goos == runtime.GOOS && t.goarch == runtime.GOARCH && t.goos != "ios" && t.goos != "android" {
		return targetToolchain{
			cc: []string{"cc"}, cxx: []string{"c++"},
			ar: []string{"ar"}, ranlib: []string{"ranlib"}, nm: []string{"nm"},
		}, nil
	}
	switch t.goos {
	case "ios":
		sdk := "iphoneos"
		triple := "arm64-apple-ios" + iosMinVersion
		if t.id() == "ios-simulator-arm64" {
			sdk = "iphonesimulator"
			triple += "-simulator"
		}
		sdkPath, err := xcrun("--sdk", sdk, "--show-sdk-path")
		if err != nil {
			return targetToolchain{}, err
		}
		clang, err := xcrun("--sdk", sdk, "--find", "clang")
		if err != nil {
			return targetToolchain{}, err
		}
		clangxx, err := xcrun("--sdk", sdk, "--find", "clang++")
		if err != nil {
			return targetToolchain{}, err
		}
		ar, err := xcrun("--sdk", sdk, "--find", "ar")
		if err != nil {
			return targetToolchain{}, err
		}
		ranlib, err := xcrun("--sdk", sdk, "--find", "ranlib")
		if err != nil {
			return targetToolchain{}, err
		}
		nm, err := xcrun("--sdk", sdk, "--find", "nm")
		if err != nil {
			return targetToolchain{}, err
		}
		flags := []string{"-target", triple, "-isysroot", sdkPath}
		return targetToolchain{
			cc:     append([]string{clang}, flags...),
			cxx:    append([]string{clangxx}, flags...),
			ar:     []string{ar},
			ranlib: []string{ranlib},
			nm:     []string{nm},
		}, nil
	case "android":
		ndk, err := androidNDK()
		if err != nil {
			return targetToolchain{}, err
		}
		hosts, _ := filepath.Glob(filepath.Join(ndk, "toolchains", "llvm", "prebuilt", "*"))
		if len(hosts) == 0 {
			return targetToolchain{}, fmt.Errorf("the NDK in %s has no clang", ndk)
		}
		sort.Strings(hosts)
		bin := filepath.Join(hosts[len(hosts)-1], "bin")
		triple := map[string]string{
			"arm64": "aarch64-linux-android",
			"amd64": "x86_64-linux-android",
			"arm":   "armv7a-linux-androideabi",
		}[t.goarch]
		if triple == "" {
			return targetToolchain{}, fmt.Errorf("no Android compiler for %s", t.goarch)
		}
		clang := filepath.Join(bin, triple+strconv.Itoa(androidMinSdk)+"-clang")
		clangxx := clang + "++"
		if runtime.GOOS == "windows" {
			clang += ".cmd"
			clangxx += ".cmd"
		}
		return targetToolchain{
			cc:     []string{clang},
			cxx:    []string{clangxx},
			ar:     []string{filepath.Join(bin, "llvm-ar")},
			ranlib: []string{filepath.Join(bin, "llvm-ranlib")},
			nm:     []string{filepath.Join(bin, "llvm-nm")},
		}, nil
	}
	return targetToolchain{
		cc:     []string{"zig", "cc", "-target", t.zig},
		cxx:    []string{"zig", "c++", "-target", t.zig},
		ar:     []string{"zig", "ar"},
		ranlib: []string{"zig", "ranlib"},
	}, nil
}

// xcrun runs xcrun with args and returns its trimmed output.
func xcrun(args ...string) (string, error) {
	out, err := exec.Command("xcrun", args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("xcrun %s: %v\n%s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

// androidNDK returns the directory of the Android NDK: ANDROID_NDK_HOME,
// ANDROID_NDK_ROOT, or the newest under the Android SDK.
func androidNDK() (string, error) {
	for _, env := range []string{"ANDROID_NDK_HOME", "ANDROID_NDK_ROOT"} {
		if dir := os.Getenv(env); dir != "" {
			return dir, nil
		}
	}
	home, _ := os.UserHomeDir()
	sdks := []string{
		os.Getenv("ANDROID_HOME"), os.Getenv("ANDROID_SDK_ROOT"),
		filepath.Join(home, "Library", "Android", "sdk"),
		filepath.Join(home, "Android", "Sdk"),
		filepath.Join(os.Getenv("LOCALAPPDATA"), "Android", "Sdk"),
	}
	for _, sdk := range sdks {
		if sdk == "" {
			continue
		}
		versions, _ := filepath.Glob(filepath.Join(sdk, "ndk", "*"))
		if len(versions) == 0 {
			continue
		}
		sort.Strings(versions)
		return versions[len(versions)-1], nil
	}
	return "", errors.New("no Android NDK: install it in Android Studio, or set ANDROID_NDK_HOME")
}

// ffmpegConfigureArgs builds only what probing media needs: the mov/mp4,
// matroska/webm, mp3, flac, ogg, wav and m4a demuxers; the common video
// and audio decoders; their parsers; libswscale; and the file protocol.
// The network protocols stay out so a crafted file cannot make the library
// fetch anything.
var ffmpegConfigureArgs = []string{
	"--disable-everything",
	"--disable-autodetect",
	"--disable-programs",
	"--disable-doc",
	"--disable-network",
	"--disable-avdevice",
	"--disable-avfilter",
	"--disable-debug",
	"--enable-avformat",
	"--enable-avcodec",
	"--enable-avutil",
	"--enable-swscale",
	"--enable-swresample",
	"--enable-protocol=file",
	"--enable-demuxer=mov,matroska,mp3,flac,ogg,wav,aac",
	"--enable-decoder=h264,hevc,vp8,vp9,av1,mpeg4,mjpeg,mp3,mp3float,aac,flac,vorbis,opus,alac,pcm_s16le",
	"--enable-parser=h264,hevc,vp8,vp9,av1,aac,mpeg4video,mpegvideo,opus,vorbis,flac,mjpeg",
	"--enable-static",
	"--disable-shared",
	"--enable-pic",
	"--enable-small",
	"--disable-stripping",
}

// symbols are the functions Go binds; the links export no others.
var symbols = []string{
	"iuf_media_abi_version",
	"iuf_media_open",
	"iuf_media_frame",
	"iuf_media_close",
	"iuf_media_free",
}

func main() {
	targetList := flag.String("targets", "host", `platforms to build: "host", "all", or a comma-separated list as darwin-arm64`)
	target := flag.String("target", "", "a single platform to build into -out <file>, without writing iuf-plugin.json, the cache or .iuf/native")
	cache := flag.String("cache", "", "the cache directory for FFmpeg's sources and builds (the user's cache by default)")
	out := flag.String("out", "", `where the built libraries go (the package's build directory by default), or the file -target writes`)
	ffmpegPrefix := flag.String("ffmpeg", "", "a host FFmpeg prefix with static libraries and headers to link instead of building one")
	jobs := flag.Int("jobs", runtime.NumCPU(), "how many compiler jobs make runs")
	rebuild := flag.Bool("rebuild", false, "rebuild FFmpeg even when its libraries are there")
	flag.Parse()

	pkgDir, err := packageDir()
	if err != nil {
		log.Fatal(err)
	}
	if *cache == "" {
		dir, err := os.UserCacheDir()
		if err != nil {
			dir = os.TempDir()
		}
		*cache = filepath.Join(dir, "iuf", "media-ffmpeg")
	}
	if *target != "" {
		if *out == "" {
			log.Fatal("-target needs -out <file>")
		}
		chosen, err := selectTargets(*target)
		if err != nil {
			log.Fatal(err)
		}
		if len(chosen) != 1 {
			log.Fatal("-target builds one platform; use -targets for several")
		}
		if *ffmpegPrefix != "" && (chosen[0].goos != runtime.GOOS || chosen[0].goarch != runtime.GOARCH) {
			log.Fatal("-ffmpeg is only for a host build")
		}
		if *ffmpegPrefix == "" {
			if err := ensureSources(*cache); err != nil {
				log.Fatal(err)
			}
		}
		if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
			log.Fatal(err)
		}
		t := chosen[0]
		log.Printf("building %s", t.id())
		prefix := *ffmpegPrefix
		if prefix == "" {
			prefix = filepath.Join(*cache, "prefix", t.id())
			if *rebuild || !exists(filepath.Join(prefix, "lib", "libavformat.a")) {
				if err := buildFFmpeg(pkgDir, *cache, prefix, t, *jobs); err != nil {
					log.Fatal(err)
				}
			}
		}
		if err := buildLibrary(pkgDir, prefix, t, *out); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *out == "" {
		*out = filepath.Join(pkgDir, "build")
	}
	chosen, err := selectTargets(*targetList)
	if err != nil {
		log.Fatal(err)
	}
	if *ffmpegPrefix != "" && (len(chosen) != 1 || chosen[0].goos != runtime.GOOS || chosen[0].goarch != runtime.GOARCH) {
		log.Fatal("-ffmpeg is only for a host build")
	}

	if *ffmpegPrefix == "" {
		if err := ensureSources(*cache); err != nil {
			log.Fatal(err)
		}
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}

	manifestPath := filepath.Join(pkgDir, nativelib.ManifestFile)
	manifest := readManifest(manifestPath)
	files := map[string]nativelib.File{}
	for _, l := range manifest.Libraries {
		if l.Name == libraryName {
			files = l.Files
		}
	}
	if files == nil {
		files = map[string]nativelib.File{}
	}
	sourceHash, err := nativelib.PathsHash(pkgDir, []string{"./native", "./internal/libbuild"})
	if err != nil {
		log.Fatal(err)
	}

	for _, t := range chosen {
		log.Printf("building %s", t.id())
		prefix := *ffmpegPrefix
		if prefix == "" {
			prefix = filepath.Join(*cache, "prefix", t.id())
			if *rebuild || !exists(filepath.Join(prefix, "lib", "libavformat.a")) {
				if err := buildFFmpeg(pkgDir, *cache, prefix, t, *jobs); err != nil {
					log.Fatal(err)
				}
			}
		}
		built := filepath.Join(*out, t.id(), t.name)
		if err := os.MkdirAll(filepath.Dir(built), 0o755); err != nil {
			log.Fatal(err)
		}
		if err := buildLibrary(pkgDir, prefix, t, built); err != nil {
			log.Fatal(err)
		}
		sum, err := fileSHA256(built)
		if err != nil {
			log.Fatal(err)
		}
		target := t.id()
		f := nativelib.File{
			Name:       t.name,
			SHA256:     sum,
			SourceHash: sourceHash,
			URL:        release + "/iufmedia-" + target + filepath.Ext(t.name),
		}
		files[target] = f
		// The CLI packages a library from the user's cache when the
		// package does not build it itself, so a fresh local build goes
		// there too: iuf build and iuf dev work before a release exists.
		cached, err := nativelib.CachePath(f)
		if err != nil {
			log.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Dir(cached), 0o755); err != nil {
			log.Fatal(err)
		}
		if err := copyFile(built, cached); err != nil {
			log.Fatal(err)
		}
		if t.goos == runtime.GOOS && t.goarch == runtime.GOARCH {
			// Programs that are not packaged apps, as under go run and go
			// test, look in the module's .iuf/native.
			root, err := nativelib.ModuleRoot(pkgDir)
			if err != nil {
				log.Fatal(err)
			}
			local := filepath.Join(nativelib.LocalDir(root, t.goos, t.goarch), t.name)
			if err := os.MkdirAll(filepath.Dir(local), 0o755); err != nil {
				log.Fatal(err)
			}
			if err := copyFile(built, local); err != nil {
				log.Fatal(err)
			}
		}
	}

	manifest.Libraries = upsert(manifest.Libraries, nativelib.Library{
		Name: libraryName,
		Generator: &nativelib.Generator{
			Go:      "./internal/libbuild",
			Sources: []string{"./native", "./internal/libbuild"},
		},
		Files: files,
	})
	raw, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	raw = append(raw, '\n')
	if old, err := os.ReadFile(manifestPath); err == nil && bytes.Equal(old, raw) {
		return
	}
	if err := os.WriteFile(manifestPath, raw, 0o644); err != nil {
		log.Fatal(err)
	}
	log.Printf("wrote %s", manifestPath)
}

// packageDir is the plugin's directory: the working directory under
// go generate, else the directory two levels above this tool's source.
func packageDir() (string, error) {
	if wd, err := os.Getwd(); err == nil {
		if _, err := os.Stat(filepath.Join(wd, "native", "iuf_media.c")); err == nil {
			return wd, nil
		}
	}
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("cannot find the plugin's directory")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..")), nil
}

// selectTargets resolves the -targets flag.
func selectTargets(spec string) ([]target, error) {
	spec = strings.TrimSpace(spec)
	if spec == "host" {
		spec = runtime.GOOS + "-" + runtime.GOARCH
	}
	if spec == "all" {
		out := make([]target, 0, len(targets))
		for _, t := range targets {
			out = append(out, t)
		}
		return out, nil
	}
	var out []target
	for part := range strings.SplitSeq(spec, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		found := false
		for _, t := range targets {
			if t.id() == part {
				out = append(out, t)
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("unknown target %q", part)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no targets to build (this machine is %s-%s)", runtime.GOOS, runtime.GOARCH)
	}
	return out, nil
}

// ensureSources downloads FFmpeg's tarball into the cache and unpacks it,
// checking its SHA-256.
func ensureSources(cache string) error {
	src := filepath.Join(cache, "ffmpeg-"+ffmpegVersion)
	if exists(filepath.Join(src, "configure")) {
		return nil
	}
	if err := os.MkdirAll(cache, 0o755); err != nil {
		return err
	}
	tarball := filepath.Join(cache, "ffmpeg-"+ffmpegVersion+".tar.xz")
	if sum, err := fileSHA256(tarball); err != nil || sum != ffmpegSHA256 {
		url := "https://ffmpeg.org/releases/ffmpeg-" + ffmpegVersion + ".tar.xz"
		log.Printf("downloading %s", url)
		if err := download(url, tarball); err != nil {
			return err
		}
		sum, err := fileSHA256(tarball)
		if err != nil {
			return err
		}
		if sum != ffmpegSHA256 {
			_ = os.Remove(tarball)
			return fmt.Errorf("%s: SHA-256 %s, want %s", tarball, sum, ffmpegSHA256)
		}
	}
	log.Printf("unpacking FFmpeg %s", ffmpegVersion)
	err := run(cache, "tar", "--force-local", "-xJf", tarball, "-C", cache).err
	if err != nil {
		// Windows' built-in tar does not support --force-local; fall back.
		err = run(cache, "tar", "-xJf", tarball, "-C", cache).err
	}
	return err
}

func download(url, path string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", url, resp.Status)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return err
	}
	return f.Close()
}

// buildFFmpeg configures and builds FFmpeg's static decode libraries for t
// and installs them into prefix.
func buildFFmpeg(pkgDir, cache, prefix string, t target, jobs int) error {
	src := filepath.Join(cache, "ffmpeg-"+ffmpegVersion)
	dir := filepath.Join(cache, "build", t.id())
	// Start from a clean tree: a failed or reconfigured build would
	// otherwise leave objects of another configuration.
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tc, err := toolchainFor(t)
	if err != nil {
		return err
	}
	host := t.goos == runtime.GOOS && t.goarch == runtime.GOARCH && t.goos != "ios" && t.goos != "android"
	args := append([]string{
		"--prefix=" + prefix,
		"--cc=" + tc.command(tc.cc),
		"--arch=" + t.arch,
		"--target-os=" + t.targetOS,
	}, ffmpegConfigureArgs...)
	if !host {
		args = append(args,
			"--enable-cross-compile",
			"--cxx="+tc.command(tc.cxx),
			"--ar="+tc.command(tc.ar),
			"--ranlib="+tc.command(tc.ranlib),
		)
		if len(tc.nm) > 0 {
			args = append(args, "--nm="+tc.command(tc.nm))
		}
	}
	args = append(args, t.configureArgs...)
	if t.goos == "linux" {
		// Zig's glibc headers omit <sys/sysctl.h> while glibc before 2.32
		// has the sysctl function FFmpeg's configure probes for; provide
		// the header (see native/compat/sys/sysctl.h).
		args = append(args, "--extra-cflags=-I"+filepath.Join(pkgDir, "native", "compat"))
	}
	if err := run(dir, "sh", append([]string{filepath.Join(src, "configure")}, args...)...).err; err != nil {
		return err
	}
	if err := run(dir, "make", "-j", fmt.Sprint(jobs)).err; err != nil {
		return err
	}
	return run(dir, "make", "install").err
}

// buildLibrary compiles native/iuf_media.c against prefix's headers and
// links it with prefix's static libraries into built, exporting only the
// functions Go binds.
func buildLibrary(pkgDir, prefix string, t target, built string) error {
	tc, err := toolchainFor(t)
	if err != nil {
		return err
	}
	cc := tc.cc
	work, err := os.MkdirTemp("", "iufmedia-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)

	obj := filepath.Join(work, "iuf_media.o")
	out := filepath.Join(work, t.name)
	compile := append(append([]string{}, cc[1:]...),
		"-O2", "-fPIC", "-fvisibility=hidden", "-fno-strict-aliasing",
		"-I"+filepath.Join(prefix, "include"),
		"-I"+filepath.Join(pkgDir, "native"),
		"-c", filepath.Join(pkgDir, "native", "iuf_media.c"),
		"-o", obj,
	)
	if res := run(work, cc[0], compile...); res.err != nil {
		return res.err
	}

	libs, err := staticLibs(prefix)
	if err != nil {
		return err
	}
	var link []string
	switch t.goos {
	case "darwin", "ios":
		exports := filepath.Join(work, "exports.txt")
		var b strings.Builder
		for _, s := range symbols {
			b.WriteString("_" + s + "\n")
		}
		if err := os.WriteFile(exports, []byte(b.String()), 0o644); err != nil {
			return err
		}
		link = append(append([]string{}, cc[1:]...),
			"-dynamiclib", "-o", out, obj, "-Wl,-dead_strip",
			"-Wl,-exported_symbols_list,"+exports,
		)
		if t.goos == "ios" {
			link = append(link, "-Wl,-install_name,@rpath/libiufmedia.framework/libiufmedia")
		}
		link = append(link, libs...)
	case "linux", "android":
		script := filepath.Join(work, "exports.map")
		var b strings.Builder
		b.WriteString("{\n\tglobal:\n")
		for _, s := range symbols {
			b.WriteString("\t\t" + s + ";\n")
		}
		b.WriteString("\tlocal:\n\t\t*;\n};\n")
		if err := os.WriteFile(script, []byte(b.String()), 0o644); err != nil {
			return err
		}
		link = append(append([]string{}, cc[1:]...),
			"-shared", "-o", out, obj,
			"-Wl,--version-script="+script,
			"-Wl,-soname,libiufmedia.so",
		)
		link = append(link, libs...)
	default:
		// A .def file keeps the export table to the functions Go binds;
		// MinGW's automatic exports would otherwise pull in FFmpeg's.
		def := filepath.Join(work, "exports.def")
		var b strings.Builder
		b.WriteString("EXPORTS\n")
		for _, s := range symbols {
			b.WriteString("\t" + s + "\n")
		}
		if err := os.WriteFile(def, []byte(b.String()), 0o644); err != nil {
			return err
		}
		link = append(append([]string{}, cc[1:]...),
			"-shared", "-o", out, obj, def,
		)
		link = append(link, libs...)
	}
	if res := run(work, cc[0], link...); res.err != nil {
		return res.err
	}
	// Linking leaves import libraries and debug symbols next to the output
	// on some platforms; only the library goes to apps.
	return copyFile(out, built)
}

// staticLibs returns FFmpeg's static link line from the prefix's
// pkg-config files.
func staticLibs(prefix string) ([]string, error) {
	cmd := exec.Command("pkg-config", "--static", "--libs", "libavformat", "libavcodec", "libswscale", "libavutil")
	cmd.Env = append(os.Environ(),
		"PKG_CONFIG_PATH=",
		"PKG_CONFIG_LIBDIR="+filepath.Join(prefix, "lib", "pkgconfig"),
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("pkg-config: %v: %s", err, strings.TrimSpace(string(out)))
	}
	return strings.Fields(string(out)), nil
}

type result struct {
	err    error
	output string
}

// run runs a command in dir and streams its output to the log, keeping the
// last lines for the error message.
func run(dir, name string, args ...string) result {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		lines := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
		if len(lines) > 40 {
			lines = lines[len(lines)-40:]
		}
		err = fmt.Errorf("%s %s: %v\n%s", name, strings.Join(args, " "), err, strings.Join(lines, "\n"))
	}
	return result{err: err, output: string(out)}
}

func exists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func copyFile(from, to string) error {
	raw, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return os.WriteFile(to, raw, 0o755)
}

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

func readManifest(path string) nativelib.Manifest {
	var manifest nativelib.Manifest
	raw, err := os.ReadFile(path)
	if err != nil {
		return manifest
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		log.Fatalf("%s: %v", path, err)
	}
	return manifest
}

// upsert replaces the library named l.Name, keeping the others, and puts
// it first.
func upsert(libs []nativelib.Library, l nativelib.Library) []nativelib.Library {
	out := []nativelib.Library{l}
	for _, existing := range libs {
		if existing.Name != l.Name {
			out = append(out, existing)
		}
	}
	return out
}
