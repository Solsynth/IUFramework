// Package express is the update window of IUF apps distributed by
// Solsynth Express (DistributionCenter). It checks the distribution API in
// the background, once a day by default, and when a new version is out it
// shows its release notes and offers to install it, skip it or remind the
// user later. The first check is soon after launch, so a version that came
// out since the app last ran shows when it opens again. Installing
// downloads the release's platform artifact with a progress bar, verifies
// its SHA-256 digest, and offers to relaunch the app into it.
//
//	iuf.Use(express.New(express.Options{
//		BaseURL: "https://api.solian.app/express",
//		Product: "00000000-0000-0000-0000-000000000000",
//	}))
//
// Add "Check for Updates…" to the app's menu, after About on macOS:
//
//	{Label: "My App", Submenu: []*iuf.MenuItem{
//		{Role: iuf.RoleAbout},
//		express.MenuItem(),
//		...
//	}},
//
// The releases are those of Options.Product on Options.Channel for the
// running platform and architecture, queried from GET
// {Options.BaseURL}/products/{Product}/update. Builds that cannot update
// themselves, such as development builds and apps installed by a package
// manager, never check in the background, and say why when the user
// checks.
//
// The window speaks the user's language when the plugin has it, and
// Options.Strings changes its texts or adds languages (see Strings).
//
// The user's choices are kept in express.json in the app's user data
// directory: whether to check automatically (AutomaticChecks), whether to
// install updates without asking (AutomaticDownloads, the checkbox of the
// update window), the version they skipped, when the app last checked and
// the installation's identifier for the server's telemetry. OnChange tells
// the app when the choices changed, for a preferences page.
package express

import (
	"context"
	"crypto/rand"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/plugins/express/internal/frontend"
	"src.solsynth.dev/islandui/iuf/power"
)

// Options configure the plugin.
type Options struct {
	// BaseURL is the base URL of the Solsynth Express distribution API,
	// such as "https://api.solian.app/express" or
	// "https://distribution.example.com/api": the URL clients append
	// /products/{Product}/update to. It must be HTTPS, or HTTP on the
	// loopback interface.
	BaseURL string
	// Product is the ID (UUID) of the app's product on the distribution
	// server: the product whose releases update the app.
	Product string
	// Channel is the release channel to follow, such as "stable", "beta"
	// or a custom channel of the product. Empty means "stable".
	Channel string
	// Platform and Architecture select the release artifact to install,
	// in the vocabulary the artifacts were uploaded with, such as
	// "macos" and "arm64". Empty means the running platform and
	// architecture: darwin is "macos", and the architecture is GOARCH.
	// An artifact of architecture "universal" serves every architecture
	// of its platform when there is no exact one.
	Platform, Architecture string
	// Interval between automatic checks. Zero means a day.
	Interval time.Duration
	// DisableAutomaticChecks turns automatic checks off until
	// SetAutomaticChecks turns them on, for apps that ask the user first or
	// only check from the menu.
	DisableAutomaticChecks bool
	// OfferRelaunch shows the update window offering to relaunch the app
	// once an update found in the background is installed without asking
	// (AutomaticDownloads), as it does after the user installed one.
	// Otherwise such an update runs at the next launch, and the window
	// offers to relaunch into it only when the user checks for updates.
	OfferRelaunch bool
	// Icon is the PNG image shown in the update window. Nil means icon.png
	// among the app's resources, the default icon of `iuf build`, when
	// there is one.
	Icon []byte
	// Language of the window, a language tag such as "fr" or "zh-Hant".
	// Empty means the user's (App.Locale): the plugin shows the language
	// that matches it best among its own and those of Strings, else
	// English.
	Language string
	// Strings change the texts of the window by language tag, or add
	// languages. Their empty fields keep the plugin's texts, else the
	// English ones:
	//
	//	Strings: map[string]express.Strings{
	//		"en": {Install: "Update Now"},
	//		"sv": {Title: "Programuppdatering", ...},
	//	}
	Strings map[string]Strings
	// ErrorDetail is the detail line the error window shows under its
	// message. Nil shows the error's own text, which names the framework
	// and is untranslated. An app that shows its users something else
	// returns that text, or an empty string to hide the line, as it logs
	// the error itself. It is called on the goroutine of the check, not
	// on the main thread, so it must be safe to call from any goroutine.
	ErrorDetail func(error) string
}

// Plugin is the plugin with empty options. Options.BaseURL and Options.Product
// are required, so an app uses New with them: this only exists for code that
// names the plugin without options, whose Setup fails saying what is missing.
var Plugin = New(Options{})

// New returns the plugin with options. Use one of them only; Options.BaseURL
// and Options.Product are required.
func New(opts Options) iuf.Plugin { return newPlugin(opts, func(s *session) { openNative(s) }) }

func init() {
	// The bridge makes the plugin for windows of other packages too.
	frontend.Plugin = func(opts any, open frontend.Open) iuf.Plugin {
		return newPlugin(opts.(Options), func(s *session) { open(s) })
	}
}

// newPlugin returns the plugin whose windows open creates.
func newPlugin(opts Options, open func(*session)) iuf.Plugin {
	u := newManager(opts, open)
	return iuf.Plugin{
		Name: "express",
		Setup: func() error {
			if err := checkStrings(opts.Strings); err != nil {
				return err
			}
			if err := checkOptions(u.opts); err != nil {
				return err
			}
			if !active.CompareAndSwap(nil, u) {
				return errors.New("another express plugin is used")
			}
			iuf.App.WhenReady(func() { go u.start() })
			return nil
		},
	}
}

// CheckForUpdates checks for updates as the user asked, from a menu item
// or a button: the update window shows right away, says when the app is up
// to date or the check failed, and shows updates the user skipped. It
// returns at once; while a check is under way it brings its window to the
// front, and while the window offers an update it checks again first, so
// that it offers a newer version that came out since.
func CheckForUpdates() {
	u := used()
	go u.begin(true)
}

// MenuItem returns a "Check for Updates…" item that calls CheckForUpdates.
func MenuItem() *iuf.MenuItem {
	return &iuf.MenuItem{
		Label: used().text().MenuItem,
		Click: func(*iuf.MenuItem, *iuf.Window) { CheckForUpdates() },
	}
}

// AutomaticChecks reports whether the app checks for updates in the
// background.
func AutomaticChecks() bool {
	u := used()
	u.load()
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.automaticChecks()
}

// SetAutomaticChecks turns checking for updates in the background on or
// off, for a preference of the app.
func SetAutomaticChecks(on bool) {
	u := used()
	u.update(func(s *state) { s.AutomaticChecks = &on })
	u.schedule()
}

// AutomaticDownloads reports whether updates found in the background are
// installed without asking: they run the next time the app starts. The
// update window offers to turn it on.
func AutomaticDownloads() bool {
	u := used()
	u.load()
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.state.AutomaticDownloads
}

// SetAutomaticDownloads turns installing updates found in the background
// without asking on or off.
func SetAutomaticDownloads(on bool) {
	used().setAutomaticDownloads(on)
}

// LastCheck returns when the app last checked for updates successfully, or
// the zero time.
func LastCheck() time.Time {
	u := used()
	u.load()
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.state.LastCheck
}

// AvailableVersion reports the newer version found by the last check, or "".
// It is empty before checking, after a failed check, and for a skipped version.
// A downloaded update keeps its version until the app relaunches.
func AvailableVersion() string {
	u := used()
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.available
}

// OnChange calls fn on the main thread after the choices of the user or the
// time of the last check or AvailableVersion changed: a check succeeded, the user answered the
// update window (its checkbox, Skip This Version), or the app called
// SetAutomaticChecks or SetAutomaticDownloads. A preferences page that shows
// AutomaticChecks, AutomaticDownloads or LastCheck reads them again. It
// returns a function that removes fn.
func OnChange(fn func()) (off func()) {
	u := used()
	return u.add(&u.changes, fn)
}

// OnInstalled calls fn on the main thread once an update is installed,
// whether the user installed it or it was installed in the background
// (AutomaticDownloads), before the app relaunches into it. On Windows and
// Linux the app's executable is then the new version's; on macOS the new
// version is staged until the app quits. It returns a function that
// removes fn.
func OnInstalled(fn func()) (off func()) {
	u := used()
	return u.add(&u.installs, fn)
}

// active is the plugin that was used.
var active atomic.Pointer[manager]

func used() *manager {
	u := active.Load()
	if u == nil {
		panic("express: the plugin is not used: call iuf.Use(express.New(express.Options{...})) before App.Run")
	}
	return u
}

// Replaced by tests.
var (
	enabled        = iuf.Updater.Installable
	check          = checkRelease
	relaunch       = iuf.App.Relaunch
	appVersion     = iuf.App.Version
	locale         = iuf.App.Locale
	now            = time.Now
	afterFunc      = time.AfterFunc
	stateDir       = func() (string, error) { return iuf.App.Path(iuf.PathUserData) }
	resourcesDir   = func() (string, error) { return iuf.App.Path(iuf.PathResources) }
	runOnMain      = iuf.RunOnMain
	firstCheckWait = 10 * time.Second
)

// release is an update that a check found.
type release struct {
	version string
	notes   string
	// force marks an update the distribution server requires to be applied
	// rather than deferred (force_update).
	force   bool
	install func(ctx context.Context, progress func(downloaded, total int64)) error
}

// checkRelease asks the distribution server for an update of the running
// app.
func checkRelease(ctx context.Context) (*release, error) {
	u := used()
	return u.distribution().check(ctx, appVersion(), u.installationID(), locale())
}

// state is what express.json keeps.
type state struct {
	// AutomaticChecks is nil until the app or the user chose.
	AutomaticChecks    *bool     `json:"automaticChecks,omitempty"`
	AutomaticDownloads bool      `json:"automaticDownloads,omitzero"`
	SkippedVersion     string    `json:"skippedVersion,omitzero"`
	LastCheck          time.Time `json:"lastCheck,omitzero"`
	// InstallationID is the random UUID the distribution server records
	// with update checks, for its telemetry. It is not a preference, so
	// changing it does not notify OnChange.
	InstallationID string `json:"installationId,omitzero"`
}

// same reports whether s keeps what o keeps.
func (s state) same(o state) bool {
	if (s.AutomaticChecks == nil) != (o.AutomaticChecks == nil) ||
		s.AutomaticChecks != nil && *s.AutomaticChecks != *o.AutomaticChecks {
		return false
	}
	return s.AutomaticDownloads == o.AutomaticDownloads &&
		s.SkippedVersion == o.SkippedVersion &&
		s.LastCheck.Equal(o.LastCheck)
}

const stateFile = "express.json"

type manager struct {
	opts Options
	// open creates the window of a session and shows it.
	open func(*session)

	// txt are the texts of the language txtLang, the last one asked for.
	textMu  sync.Mutex
	txt     *text
	txtLang string

	loadOnce sync.Once
	mu       sync.Mutex
	file     string // "" when the state cannot be saved
	state    state
	// changes are the functions of OnChange, and installs those of
	// OnInstalled, in the order they were added.
	changes  []*func()
	installs []*func()
	// running is set once the app is ready and can update itself: only
	// then are checks scheduled.
	running bool
	timer   *time.Timer
	// failed is when the last check failed, and installFailed when the
	// last silent background install failed; both retry sooner than the
	// interval.
	failed        time.Time
	installFailed time.Time
	// launchChecked is set once a check began since launch: until then the
	// next one is soon, however recent the last check of an earlier launch.
	launchChecked bool
	// session is the check in progress; installed the update installed
	// while the app runs, which runs at the next launch.
	session   *session
	installed *release
	available string
}

func newManager(opts Options, open func(*session)) *manager {
	if opts.Interval <= 0 {
		opts.Interval = 24 * time.Hour
	}
	opts.BaseURL = strings.TrimRight(strings.TrimSpace(opts.BaseURL), "/")
	opts.Product = strings.TrimSpace(opts.Product)
	if opts.Channel == "" {
		opts.Channel = "stable"
	}
	if opts.Platform == "" {
		opts.Platform = platformName()
	}
	if opts.Architecture == "" {
		opts.Architecture = architectureName()
	}
	return &manager{opts: opts, open: open}
}

// distribution returns where to check for updates.
func (u *manager) distribution() distribution {
	return distribution{
		baseURL:      u.opts.BaseURL,
		product:      u.opts.Product,
		channel:      u.opts.Channel,
		platform:     u.opts.Platform,
		architecture: u.opts.Architecture,
	}
}

// installationID returns the UUID that identifies this installation to the
// distribution server, keeping a random one in the state file.
func (u *manager) installationID() string {
	u.load()
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.state.InstallationID == "" {
		u.state.InstallationID = newUUID()
		u.save()
	}
	return u.state.InstallationID
}

// newUUID returns a random version 4 UUID, or "" when the system cannot make
// one.
func newUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return ""
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// detail returns the detail line the error window shows for err: the
// app's own text for it, if it has one (Options.ErrorDetail), else the
// error's own text.
func (u *manager) detail(err error) string {
	if f := u.opts.ErrorDetail; f != nil {
		return f(err)
	}
	return err.Error()
}

// text returns the texts of the window in the language the app shows now
// (Options.Language, else App.Locale): after App.SetLocale, or a change of
// the user's languages, the next window and menu item take the new one.
func (u *manager) text() *text {
	lang := u.opts.Language
	if lang == "" {
		lang = locale()
	}
	u.textMu.Lock()
	defer u.textMu.Unlock()
	if u.txt == nil || lang != u.txtLang {
		u.txt, u.txtLang = newText(lang, u.opts.Strings), lang
	}
	return u.txt
}

// start schedules the automatic checks, once the app is ready.
func (u *manager) start() {
	if !enabled() {
		return
	}
	u.load()
	u.mu.Lock()
	u.running = true
	u.mu.Unlock()
	// Timers stop while the computer sleeps: check what is due on waking.
	power.Power.OnResume(func() { go u.schedule() })
	u.schedule()
}

// load reads the state file, once.
func (u *manager) load() {
	u.loadOnce.Do(func() {
		dir, err := stateDir()
		if err != nil {
			return
		}
		u.mu.Lock()
		defer u.mu.Unlock()
		file := filepath.Join(dir, stateFile)
		data, err := os.ReadFile(file)
		switch {
		case err == nil:
			_ = json.Unmarshal(data, &u.state) // a damaged file is ignored
		case !errors.Is(err, fs.ErrNotExist):
			// One that cannot be read is not saved over, which would lose
			// the version the user skipped: the state stays in memory.
			return
		}
		u.file = file
	})
}

// update changes the state, saves it, and calls the functions of OnChange
// when it changed.
func (u *manager) update(fn func(*state)) {
	u.load()
	u.mu.Lock()
	before := u.state
	beforeAvailable := u.available
	fn(&u.state)
	u.save()
	var changes []*func()
	if !u.state.same(before) || u.available != beforeAvailable {
		changes = slices.Clone(u.changes)
	}
	u.mu.Unlock()
	call(changes)
}

// call calls fns on the main thread, from a goroutine of its own: no
// caller waits for the main thread.
func call(fns []*func()) {
	if len(fns) == 0 {
		return
	}
	go runOnMain(func() {
		for _, fn := range fns {
			(*fn)()
		}
	})
}

// save writes the state file. u.mu is held.
func (u *manager) save() {
	if u.file == "" {
		return
	}
	data, err := json.Marshal(u.state, json.Deterministic(true))
	if err != nil {
		return
	}
	if err := os.WriteFile(u.file+".tmp", data, 0o644); err == nil {
		_ = os.Rename(u.file+".tmp", u.file)
	}
}

// add adds fn to the functions fns, which u.mu guards, and returns a
// function that removes it.
func (u *manager) add(fns *[]*func(), fn func()) (off func()) {
	p := &fn
	u.mu.Lock()
	*fns = append(*fns, p)
	u.mu.Unlock()
	return func() {
		u.mu.Lock()
		defer u.mu.Unlock()
		*fns = slices.DeleteFunc(*fns, func(q *func()) bool { return q == p })
	}
}

func (u *manager) automaticChecks() bool {
	if u.state.AutomaticChecks != nil {
		return *u.state.AutomaticChecks
	}
	return !u.opts.DisableAutomaticChecks
}

func (u *manager) setAutomaticDownloads(on bool) {
	reschedule := false
	u.update(func(s *state) {
		s.AutomaticDownloads = on
		if !on && !u.installFailed.IsZero() {
			u.installFailed = time.Time{}
			reschedule = true
		}
	})
	if reschedule {
		u.schedule()
	}
}

// schedule arms the timer of the next automatic check.
func (u *manager) schedule() {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.timer != nil {
		u.timer.Stop()
		u.timer = nil
	}
	if !u.running || u.session != nil || u.installed != nil || !u.automaticChecks() {
		return
	}
	wait := firstCheckWait
	if u.launchChecked {
		t := now()
		installFailed := u.installFailed
		if !u.state.AutomaticDownloads {
			installFailed = time.Time{}
		}
		wait = max(nextCheck(u.state.LastCheck, u.failed, installFailed, u.opts.Interval, t).Sub(t), firstCheckWait)
	}
	u.timer = afterFunc(wait, func() { u.begin(false) })
}

// nextCheck returns when the next automatic check is due: an interval
// after the last successful one, pulled in to an hour at most after a
// failed background install, and pushed out to an hour at most after a
// failed check.
func nextCheck(last, failed, installFailed time.Time, interval time.Duration, now time.Time) time.Time {
	if last.After(now) { // the clock was set back
		last = now
	}
	backoff := min(interval, time.Hour)
	due := last.Add(interval)
	if !installFailed.IsZero() {
		if installFailed.After(now) {
			installFailed = now
		}
		if retry := installFailed.Add(backoff); retry.Before(due) {
			due = retry
		}
	}
	if !failed.IsZero() {
		if failed.After(now) {
			failed = now
		}
		if retry := failed.Add(backoff); retry.After(due) {
			due = retry
		}
	}
	return due
}

// checked records the outcome of a check. force is set for an update the
// server requires to be applied.
func (u *manager) checked(err error, version string, force, user bool) {
	u.mu.Lock()
	if err != nil {
		u.failed = now()
		u.mu.Unlock()
		u.update(func(*state) { u.available = "" })
		return
	}
	u.failed = time.Time{}
	u.installFailed = time.Time{}
	u.mu.Unlock()
	t := now()
	u.update(func(s *state) {
		s.LastCheck = t
		u.available = version
		if !user && !force && s.SkippedVersion == version {
			u.available = ""
		}
	})
}

// begin starts a check, or makes the one under way show its window when
// the user asked for it.
func (u *manager) begin(user bool) {
	u.load()
	// Its window speaks the app's language when the check begins. Out of
	// u.mu: the first App.Locale asks the main thread.
	t := u.text()
	u.mu.Lock()
	if s := u.session; s != nil {
		u.mu.Unlock()
		if user && !s.recheck() {
			s.promote()
		}
		return
	}
	if !user && u.installed != nil {
		u.mu.Unlock()
		return
	}
	s := newSession(u, t, user)
	u.session = s
	u.launchChecked = true
	if u.timer != nil {
		u.timer.Stop()
		u.timer = nil
	}
	u.mu.Unlock()
	u.run(s)
}

// end closes the window of a session and schedules the next check.
func (u *manager) end(s *session) {
	u.mu.Lock()
	if u.session == s {
		u.session = nil
	}
	u.mu.Unlock()
	s.close()
	u.schedule()
}

// run checks for updates and drives the update window.
func (u *manager) run(s *session) {
	defer u.end(s)
	t := s.t
	if !enabled() {
		u.update(func(*state) { u.available = "" })
		s.set(t.unavailableView())
		s.show()
		s.wait()
		return
	}
	u.mu.Lock()
	installed := u.installed
	u.mu.Unlock()
	if installed != nil {
		u.offerRelaunch(s, installed)
		return
	}

	s.set(t.checkingView())
	if s.User() {
		s.show()
	}
	r, err := check(s.ctx)
	if s.ctx.Err() != nil {
		return // canceled
	}
	version := ""
	force := false
	if err == nil && r != nil {
		version, force = r.version, r.force
	}
	u.checked(err, version, force, s.User())
	switch {
	case err != nil:
		if s.User() {
			s.set(t.errorView(t.CheckError, u.detail(err)))
			s.wait()
		}
		return
	case r == nil:
		if s.User() {
			s.set(t.upToDateView())
			s.wait()
		}
		return
	}

	u.mu.Lock()
	skipped := u.state.SkippedVersion == r.version && !r.force
	automatic := u.state.AutomaticDownloads
	u.mu.Unlock()
	if !s.User() {
		if skipped {
			return
		}
		if automatic {
			u.install(s, r)
			return
		}
	}
	r, resp := u.offer(s, r, automatic)
	if resp.action == actionClose {
		return
	}
	u.update(func(st *state) {
		st.AutomaticDownloads = resp.automaticDownloads
		if resp.action == actionSkip {
			st.SkippedVersion = r.version
			u.available = ""
		}
	})
	if resp.action == actionInstall {
		// A newer version may have come out while the window was open.
		s.set(t.checkingView())
		r = u.recheck(s, r)
		if s.ctx.Err() != nil {
			return // canceled
		}
		u.install(s, r)
	}
}

// offer shows the window offering r and waits for the user's response.
// CheckForUpdates meanwhile checks again, and a newer version found takes
// the place of r. It returns the release offered last.
func (u *manager) offer(s *session, r *release, automatic bool) (*release, response) {
	t := s.t
	// Offering before the window shows the offer: CheckForUpdates as soon
	// as it does checks again, rather than only bringing it to the front.
	s.setOffering(true)
	defer s.setOffering(false)
	s.set(t.availableView(r, automatic))
	s.show()
	for {
		select {
		case resp := <-s.responses:
			return r, resp
		case <-s.rechecks:
			if newer := u.recheck(s, r); newer != r {
				r = newer
				u.mu.Lock()
				automatic = u.state.AutomaticDownloads
				u.mu.Unlock()
				s.set(t.availableView(r, automatic))
			}
			s.promote()
		case <-s.ctx.Done():
			return r, response{action: actionClose}
		}
	}
}

// recheck checks for updates again while the window offers r, and returns
// the newer release it finds, else r: when the check fails, finds nothing
// newer or is canceled, r stays.
func (u *manager) recheck(s *session, r *release) *release {
	found, err := check(s.ctx)
	if err != nil || found == nil || s.ctx.Err() != nil {
		return r
	}
	if iuf.CompareUpdateVersions(found.version, r.version) > 0 {
		r = found
	}
	u.checked(nil, r.version, r.force, true)
	return r
}

// install downloads and installs r, showing its progress when the window
// shows, then offers to relaunch: when the window shows, or for an update
// installed in the background, when OfferRelaunch asks.
func (u *manager) install(s *session, r *release) {
	t := s.t
	s.set(t.downloadingView(0, 0))
	err := r.install(s.ctx, func(downloaded, total int64) {
		if downloaded < total {
			s.set(t.downloadingView(downloaded, total))
		} else {
			s.set(t.installingView())
		}
	})
	if s.ctx.Err() != nil {
		return // canceled
	}
	if err != nil {
		if s.User() || s.isShown() {
			s.set(t.errorView(t.InstallError, u.detail(err)))
			s.show()
			s.wait()
		} else {
			u.mu.Lock()
			u.installFailed = now()
			u.mu.Unlock()
		}
		return
	}
	u.mu.Lock()
	u.installed = r
	u.installFailed = time.Time{}
	installs := slices.Clone(u.installs)
	u.mu.Unlock()
	call(installs)
	if s.User() || s.isShown() || u.opts.OfferRelaunch {
		u.offerRelaunch(s, r)
	}
}

func (u *manager) offerRelaunch(s *session, r *release) {
	s.set(s.t.readyView(r))
	s.show()
	if s.wait().action == actionRelaunch {
		relaunch()
	}
}
