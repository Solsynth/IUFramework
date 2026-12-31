package iuf

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"unicode/utf8"

	"src.solsynth.dev/islandui/iuf/internal/platform"
	"src.solsynth.dev/islandui/iuf/internal/surface"
)

var errLoopStopped = errors.New("iuf: the event loop has stopped")

// ShellModule integrates with the desktop environment.
type ShellModule struct{}

// Shell opens URLs and files with the default applications.
var Shell ShellModule

// OpenExternal opens a URL with the default application, e.g. a web page
// in the default browser. It requires a URL with a scheme (not a file
// path or command name; use OpenPath for local files) and rejects script
// schemes such as javascript:. For URLs from untrusted content, check
// ui.SafeToOpen so only http, https and mailto URLs open.
func (ShellModule) OpenExternal(url string) error {
	needsApp("Shell.OpenExternal")
	if !surface.OpenableURL(url) {
		return fmt.Errorf("iuf: invalid URL %q", url)
	}
	return onMainValue(func() error { return backend().Shell().OpenExternal(url) })
}

// OpenPath opens a file or directory with the default application.
func (ShellModule) OpenPath(path string) error {
	needsApp("Shell.OpenPath")
	return onMainValue(func() error { return backend().Shell().OpenPath(path) })
}

// Desktop backends keep the file manager out of Shell so an app that
// never reveals an item links none of it. The fake desktop, phones and
// browsers implement it on the shell itself.
func fileManager() platform.FileManager {
	if m, ok := backend().Shell().(platform.FileManager); ok {
		return m
	}
	return systemFileManager()
}

// ShowItemInFolder asks the file manager to select a file or directory.
// Use [ShellModule.RevealItem] to learn of errors.
func (ShellModule) ShowItemInFolder(path string) {
	needsApp("Shell.ShowItemInFolder")
	if _, err := itemPath("show", path); err != nil {
		return
	}
	onMain(func() { fileManager().ShowItemInFolder(path) })
}

// itemPath returns the absolute path of the item to op. An empty path names
// none, though filepath.Abs makes the working directory of it, and a C
// string ends at a NUL, where the path would name another item.
func itemPath(op, path string) (string, error) {
	if path == "" || strings.IndexByte(path, 0) >= 0 {
		return "", &os.PathError{Op: op, Path: path, Err: os.ErrInvalid}
	}
	return filepath.Abs(path)
}

// RevealItem asks the file manager to select the file or directory at path
// in its parent folder. A relative path is relative to the working directory.
// On Linux, if the file manager does not support selection, it opens the
// parent folder instead. Phones and browsers return [errors.ErrUnsupported].
//
// A nil error means the system accepted the request. The file manager may
// still be opening its window when RevealItem returns.
func (ShellModule) RevealItem(path string) error {
	needsApp("Shell.RevealItem")
	abs, err := itemPath("reveal", path)
	if err != nil {
		return err
	}
	return nativeCall(func(done func(nativeResult)) {
		finish := func(err error) { done(nativeResult{err: err}) }
		m := fileManager()
		if runtime.GOOS != "darwin" && runtime.GOOS != "windows" && runtime.GOOS != "linux" {
			m.RevealItem(abs, finish)
			return
		}
		// A file manager can accept a request for a missing item. Check
		// the item itself, even when it is a symlink. A network share
		// can be slow, so keep the lookup off the main thread.
		go func() {
			_, err := os.Lstat(abs)
			postMain(func() {
				if nativeCalls.stopped {
					return // quitting already answered the call
				}
				if err != nil {
					finish(err)
					return
				}
				m.RevealItem(abs, finish)
			})
		}()
	}).err
}

// TrashItem moves a file or directory to the trash, the recycle bin on
// Windows. A relative path is relative to the working directory, and an
// empty one is an error. It fails, and leaves the item where it is, when
// the item cannot go to the trash and would be deleted permanently instead:
// on Windows one too big for the recycle bin, or on a drive without one, as
// network shares are. In the rare case Windows deletes it for good all the
// same, TrashItem fails and says it was deleted.
func (ShellModule) TrashItem(path string) error {
	needsApp("Shell.TrashItem")
	abs, err := itemPath("trash", path)
	if err != nil {
		return err
	}
	return onMainValue(func() error { return backend().Shell().TrashItem(abs) })
}

// TrashItemResult moves a file or directory to the trash and returns the
// path where it landed inside the trash directory, so an app can put it
// back exactly. A relative path is relative to the working directory, and
// an empty one is an error.
//
// It is supported on macOS, Windows and Linux; in browsers it returns
// ("", ErrUnsupported).
//
// The returned path is where the system left the item, which may not be
// the same name as the input: the trash renames an item that collides
// with one already there (Finder: "foo.txt" -> "foo 2.txt"; Windows: a
// $R file of the recycle bin; Linux: the name GIO picked in the trash's
// files directory).
func (ShellModule) TrashItemResult(path string) (string, error) {
	needsApp("Shell.TrashItemResult")
	abs, err := itemPath("trash", path)
	if err != nil {
		return "", err
	}
	var trashPath string
	err = onMainValue(func() error {
		trashPath, err = backend().Shell().TrashItemResult(abs)
		return err
	})
	return trashPath, err
}

// PreviewItem shows the item at path in the Quick Look panel, the preview
// Finder opens with the space bar. A relative path is relative to the
// working directory.
//
// It is supported on macOS only; all other platforms return ErrUnsupported.
func (ShellModule) PreviewItem(path string) error {
	needsApp("Shell.PreviewItem")
	abs, err := itemPath("preview", path)
	if err != nil {
		return err
	}
	return onMainValue(func() error { return backend().Shell().PreviewItem(abs) })
}

// FileIcon returns the icon the file manager shows for a file, a folder or
// an application, as a PNG image of size by size pixels: pass the size in
// DIPs times the display's scale factor for a sharp icon. On Windows path
// may also name a shell item, such as an app of the Start menu by its
// shell:AppsFolder\<AppUserModelID> path; on Linux, the icon of a desktop
// entry (.desktop) is its application's, from the icon theme. It fails
// in browsers.
func (ShellModule) FileIcon(path string, size int) ([]byte, error) {
	needsApp("Shell.FileIcon")
	if size <= 0 {
		return nil, errors.New("iuf: Shell.FileIcon: size must be positive")
	}
	var png []byte
	err := onMainValue(func() (err error) {
		png, err = backend().Shell().FileIcon(path, size)
		return err
	})
	return png, err
}

// TypeIcon returns the icon the file manager shows for files with the
// extension ext, such as "pdf" or ".pdf", as a PNG image of size by size
// pixels, as FileIcon does, though no such file needs to exist: the icon
// of an attachment not yet downloaded. It fails in browsers.
func (ShellModule) TypeIcon(ext string, size int) ([]byte, error) {
	needsApp("Shell.TypeIcon")
	if size <= 0 {
		return nil, errors.New("iuf: Shell.TypeIcon: size must be positive")
	}
	ext = strings.TrimPrefix(ext, ".")
	var png []byte
	err := onMainValue(func() (err error) {
		png, err = backend().Shell().TypeIcon(ext, size)
		return err
	})
	return png, err
}

// InstalledApp is an application installed on the computer, which
// Shell.InstalledApps lists.
type InstalledApp struct {
	// Name is the name the system shows for it, in the user's language.
	Name string
	// ID identifies it: its bundle identifier on macOS (or its path for a
	// bundle without one), its AppUserModelID on Windows (for a desktop
	// app without one, its path under a known folder), and its desktop
	// file ID on Linux, such as org.gnome.Nautilus.desktop.
	ID string
	// Path is where it is: its .app bundle on macOS, its item of the
	// Applications folder on Windows (shell:AppsFolder\<ID>), and its
	// desktop entry on Linux. Shell.FileIcon draws its icon.
	Path string
}

// InstalledApps lists the applications installed on the computer, sorted
// by name, as a launcher shows them:
//
//   - macOS: the .app bundles in /Applications, /System/Applications,
//     ~/Applications and CoreServices' Applications, and in their
//     folders (Utilities), plus Finder.
//   - Windows: the Start menu's All apps, desktop and packaged apps
//     alike (the shell's Applications folder).
//   - Linux: the applications of the desktop entries menus show.
//
// It reads the disk: call it from a goroutine of its own, which it does not
// block the main thread from. Browsers return an error.
func (ShellModule) InstalledApps() ([]InstalledApp, error) {
	needsApp("Shell.InstalledApps")
	if !isMainThread() {
		App.waitReady()
	}
	found, err := backend().Applications()
	if err != nil {
		return nil, err
	}
	apps := make([]InstalledApp, len(found))
	for i, a := range found {
		apps[i] = InstalledApp(a)
	}
	slices.SortStableFunc(apps, func(a, b InstalledApp) int {
		return cmp.Or(strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), strings.Compare(a.Path, b.Path))
	})
	return apps, nil
}

// LaunchApp starts an application of InstalledApps, or brings it to the
// front if it runs. See LaunchAppWithOptions to pass arguments.
func (ShellModule) LaunchApp(app InstalledApp) error {
	needsApp("Shell.LaunchApp")
	if app.Path == "" {
		return errors.New("iuf: Shell.LaunchApp: the app has no path")
	}
	return onMainValue(func() error { return backend().Shell().OpenApplication(app.Path) })
}

// LaunchOptions configures a new process started by Shell.
type LaunchOptions struct {
	// Args are the arguments after the executable name, passed without
	// shell expansion. Each entry is one argument, even an empty string.
	Args []string
	// Env is the environment as KEY=value pairs. The last value of a key
	// wins. A nil slice inherits the current environment. An empty slice
	// inherits nothing. As in os/exec, Windows adds SYSTEMROOT if missing.
	Env []string
	// Dir is the working directory. The default is the current directory.
	// With a nil Env, setting Dir also updates PWD on macOS and Linux.
	Dir string
}

// LaunchAppWithOptions calls [ShellModule.LaunchApp] when Args and Dir
// are empty and Env is nil. Otherwise it starts a new process with
// [ShellModule.LaunchExecutable] so the options take effect.
// For a Linux desktop entry or a Windows Start menu item or shortcut,
// passing options returns an error matching [errors.ErrUnsupported].
// Use the executable's path instead.
func (s ShellModule) LaunchAppWithOptions(app InstalledApp, options LaunchOptions) error {
	needsApp("Shell.LaunchAppWithOptions")
	if len(options.Args) == 0 && options.Env == nil && options.Dir == "" {
		if !validLaunchString(app.Path) {
			return errors.New("iuf: Shell.LaunchAppWithOptions: invalid application path")
		}
		return s.LaunchApp(app)
	}
	return s.LaunchExecutable(app.Path, options)
}

// LaunchExecutable starts a new process even with zero options. It returns
// as soon as the process starts, without waiting for it to exit. The app
// may itself hand off to another instance and quit.
//
// The path names an executable (.exe on Windows) or a .app bundle on
// macOS, which LaunchServices starts as a new instance: the call returns
// once the app has checked in, without holding the main thread, and Env
// adds to its environment. Relative paths are resolved
// from the caller's working directory, without searching PATH.
// Browsers and phones return an error matching [errors.ErrUnsupported].
func (ShellModule) LaunchExecutable(path string, options LaunchOptions) error {
	needsApp("Shell.LaunchExecutable")
	if path == "" || !validLaunchString(path) || !validLaunchString(options.Dir) {
		return errors.New("iuf: Shell.LaunchExecutable: invalid path or working directory")
	}
	for i, arg := range options.Args {
		if !validLaunchString(arg) {
			return fmt.Errorf("iuf: Shell.LaunchExecutable: invalid Args[%d]", i)
		}
	}
	for i, entry := range options.Env {
		key := entry
		if runtime.GOOS == "windows" {
			// os.Environ can include drive directories such as =C:=C:\work.
			key = strings.TrimPrefix(key, "=")
		}
		if strings.IndexByte(key, '=') <= 0 || !validLaunchString(entry) {
			return fmt.Errorf("iuf: Shell.LaunchExecutable: invalid Env[%d], want KEY=value", i)
		}
	}
	// Start on the main thread, but wait for the answer off it: macOS
	// answers for a bundle once the app has checked in.
	ch := make(chan error, 1)
	start := func() {
		if launcher, ok := backend().Shell().(platform.ProcessLauncher); ok {
			ch <- launcher.LaunchExecutable(path, platform.LaunchOptions(options))
			return
		}
		launchExecutable(path, platform.LaunchOptions(options), func(err error) { deliver(ch, err) })
	}
	if isMainThread() {
		start()
	} else if !postMain(start) {
		return errLoopStopped
	}
	return await(ch)
}

// Windows converts the command line and environment to UTF-16. Refuse
// strings it would change in the conversion.
func validLaunchString(s string) bool {
	return strings.IndexByte(s, 0) < 0 && (runtime.GOOS != "windows" || utf8.ValidString(s))
}

// DefaultApp returns the application the system would use to open url, the
// default handler for it: the browser for a web URL, the editor for a
// text file, and so on. url may be a web URL such as https://example.com,
// a file:// URL, or any URL whose scheme is registered with the system.
// It is supported on macOS, Linux and Windows; other platforms return
// ErrUnsupported. It reads system associations: call it from a goroutine of
// its own, which it does not block the main thread from.
func (ShellModule) DefaultApp(url string) (InstalledApp, error) {
	needsApp("Shell.DefaultApp")
	if !isMainThread() {
		App.waitReady()
	}
	app, err := backend().Shell().DefaultApp(url)
	return InstalledApp(app), err
}

// Beep plays the system alert sound.
func (ShellModule) Beep() {
	needsApp("Shell.Beep")
	onMain(func() { backend().Shell().Beep() })
}
