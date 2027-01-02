# Express

The express plugin gives an app distributed by Solsynth Express
(DistributionCenter) the update window that Mac users know from Sparkle, on
every platform: it checks the product's releases on the distribution server
in the background, shows the release notes of a new version and offers to
install it, skip it or remind the user later, then downloads the release's
artifact for the platform with a progress bar, verifies its SHA-256 digest
and relaunches the app into it. It is all Go, with no npm package, and works
in apps of web pages and of [native UI](../ui/README.md) alike. Its window
is drawn in native UI, so it needs no webview: neither WebKitGTK on Linux
nor the WebView2 runtime on Windows.

Unlike the update window built on `iuf.Updater`, the plugin does not read the
signed update feed of iuf.config.ts: it asks a Solsynth Express distribution
server for releases and verifies the artifact with the `size` and `sha256`
the server reports over HTTPS. The archive format is the one `iuf build`
writes.

## Set up

1. Make the key pair that signs update archives:

```sh
iuf keygen
```

It writes `iuf-update.key` (secret) and `iuf-update.pub` (public) to
`iuf/update-keys` in the user's configuration directory, or to `-o <dir>`.
Put the contents of `iuf-update.pub` in `updates.publicKey` and keep
`iuf-update.key` out of the repository: in a password manager and in the
`IUF_UPDATER_PRIVATE_KEY` secret of CI. `iuf build` reads the secret from
`IUF_UPDATER_PRIVATE_KEY`, or from the path in `updates.privateKey`.

2. Use the plugin in Go, with the distribution API's base URL (the URL that
`/products/{id}/update` is appended to, such as
`https://api.solian.app/express`, `https://api.solian.app/dist` or
`https://distribution.example.com/api`) and the product's ID (UUID):

```go
import (
	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/plugins/express"
)

func main() {
	iuf.Use(express.New(express.Options{
		BaseURL: "https://api.solian.app/express",
		Product: "00000000-0000-0000-0000-000000000000",
	}))
	// ...
}
```

3. Add the product and the public key to `updates` in `iuf.json` or
`iuf.config.ts`:

```ts
export default defineConfig({
  updates: {
    publicKey: "…the contents of iuf-update.pub…",
    express: {
      baseUrl: "https://api.solian.app/express",
      product: "00000000-0000-0000-0000-000000000000",
      // channel: "stable", // "rolling" publishes each release as artifacts arrive
    },
  },
});
```

4. Create a product-scoped upload key once in the Solsynth Express console
for the product (or with `POST /products/{product}/upload-api-keys`), and
save its plaintext immediately as `DISTRIBUTION_UPLOAD_KEY`: it is shown only
when created. Then build the app
and publish its update archives:

```sh
IUF_UPDATER_PRIVATE_KEY=… iuf build --platform darwin/universal,windows/amd64,linux/amd64
DISTRIBUTION_UPLOAD_KEY=… iuf publish --platform express
```

`iuf publish --platform express` uploads the archives of the build's version
to the release on the product, with `DISTRIBUTION_UPLOAD_KEY`, and attaches
them for their platform and architecture. `DISTRIBUTION_API_BASE_URL` and
`DISTRIBUTION_PRODUCT_ID` override `updates.express.baseUrl` and
`updates.express.product`; `--base-url`, `--product`, `--channel`, `--version`
and `--file` override the flags and configuration. With `--publish`, or on
the `rolling` channel, it publishes the release too; with no archives to
upload, `--publish` publishes the release of the configured version by
itself. Otherwise review the release in the Solsynth Express console and
publish it there, or publish it with `iuf publish --platform express
--publish` (or a publisher's Sphere token in `DISTRIBUTION_TOKEN` or
`SPHERE_ACCESS_TOKEN`) when the release was not created by the upload key.
With no `github` or `url` in `updates`, the update files, manifests and delta
updates are not written: the archives are checked by the size and SHA-256 of
the Express release.

Set `Options.Platform` and `Options.Architecture` when the artifacts use a
different vocabulary from the defaults: `macos`, `windows`, `linux`, and the
Go architecture (`amd64`, `arm64`; a `darwin/universal` build is published
as `universal`).

- It checks in the background 10 seconds after launch, then once a day
  while the app runs, so a version that came out since the app last ran
  shows when it opens again. When a new version is out, a window shows its
  release notes and offers **Install Update**, **Remind Me Later** and
  **Skip This Version**. Background checks do not offer a skipped version
  again, but offer the next one.
- A release published with `force_update: true` cannot be skipped or
  deferred: the window offers only **Install Update**, and a background
  check shows it even when that version was skipped.
- Installing downloads the release artifact for the running platform and
  architecture with a progress bar, checks its size and SHA-256 digest,
  then offers to relaunch; otherwise the update runs at the next launch.
- With the window's "Automatically download and install updates in the
  future" checked, background checks install updates without asking, and
  they run at the next launch, unless the app sets `OfferRelaunch`.
- The release notes and title shown are the response's `descriptions` and
  `titles` for the app's locale, else `release_notes` and `title`.

Builds that cannot update themselves, such as development builds and apps
installed by a package manager, never check in the background, and the
window says why when the user checks.

## Checking from the menu

`express.CheckForUpdates()` checks as the user asked: the window shows at
once, and says when the app is up to date or the check failed. It also
shows updates the user skipped. `express.MenuItem()` is a "Check for
Updates…" item that calls it, which goes after About on macOS:

```go
iuf.App.SetMenu(iuf.NewMenu([]*iuf.MenuItem{
	{Label: "My App", Submenu: []*iuf.MenuItem{
		{Role: iuf.RoleAbout},
		express.MenuItem(),
		iuf.Separator(),
		{Role: iuf.RoleQuit},
	}},
	{Role: iuf.RoleEditMenu},
	{Role: iuf.RoleWindowMenu},
}))
```

A button of the app's page can call `CheckForUpdates` through a bound
method, too. While a check is under way, calling it again brings its
window to the front.

## Options

`express.New` takes options:

```go
iuf.Use(express.New(express.Options{
	BaseURL:                "https://api.solian.app/express",
	Product:                "00000000-0000-0000-0000-000000000000",
	Channel:                "beta",         // default "stable"
	Platform:               "macos",        // default the running platform
	Architecture:           "arm64",        // default the running architecture
	Interval:               12 * time.Hour, // between checks (default a day)
	DisableAutomaticChecks: true,           // until SetAutomaticChecks(true)
	OfferRelaunch:          true,           // after installing in the background too
	Icon:                   iconPNG,        // default: icon.png among the resources
}))
```

- `BaseURL` and `Product` are required. `BaseURL` is the distribution API
  base: requests go to `{BaseURL}/products/{Product}/update` and to the
  artifacts' `download_url`, and it must be HTTPS (or the loopback
  interface, for tests).
- `Channel` is the product's release channel to follow, `stable` by default.
- `Platform` and `Architecture` select the artifact to install, by the
  artifact's `platform` and `architecture`; by default the running machine's
  (`darwin` is `macos`, and `amd64`, `arm64` are the Go architectures;
  `universal` serves every architecture).
- `Interval` is the time between background checks, a day by default.
- `DisableAutomaticChecks` turns background checks off until
  `SetAutomaticChecks(true)`, for apps that ask the user first or only
  check from the menu.
- `OfferRelaunch` shows the window offering to relaunch once an update
  found in the background is installed without asking, as after the user
  installs one. Otherwise such an update runs at the next launch, and the
  window offers to relaunch into it only when the user checks for updates.
- `Icon` is the PNG image of the window; by default, `icon.png` among the
  app's resources, the icon that `iuf build` uses, when there is one.
- `Language` and `Strings` choose and change the window's texts (see
  [languages](#languages)).
- `ErrorDetail` is the detail line the window shows under the message of
  an error. By default it is the error's own text, which names the
  framework and is not translated. An app that shows its users something
  else returns that text instead, or an empty string to hide the line, as
  it logs the error itself. It is called on the goroutine of the check,
  not on the main thread, so it must be safe to call from any goroutine:

```go
express.New(express.Options{
	BaseURL: "https://api.solian.app/express",
	Product: "00000000-0000-0000-0000-000000000000",
	ErrorDetail: func(err error) string {
		log.Print("the update check failed: ", err)
		return "The update server is unreachable. Try again later."
	},
})
```

## Preferences

The user's choices are kept in `express.json` in `PathUserData`.
`AutomaticChecks` and `AutomaticDownloads` read them and
`SetAutomaticChecks` and `SetAutomaticDownloads` change them, for a
preferences page; `LastCheck` returns when the app last checked, and
`AvailableVersion` the newer version it found, for a badge or a settings
row ("Version 1.4 is available"): empty before a check, after one that
failed or found nothing, and for a skipped version.
`OnChange` calls a function on the main thread whenever one of them
changed, after a check (`AvailableVersion` too) or an answer in the update window as well, so the
page can show them again:

```go
// UpdatePreferences tells the preferences page what they are now.
var UpdatePreferences = iuf.NewEvent[Prefs]("update-preferences")

express.OnChange(func() {
	UpdatePreferences.Broadcast(Prefs{
		AutomaticChecks:    express.AutomaticChecks(),
		AutomaticDownloads: express.AutomaticDownloads(),
		LastCheck:          express.LastCheck(),
	})
})
```

`OnInstalled` calls a function on the main thread once an update is
installed, from the update window or in the background, before the app
relaunches into it. On Windows and Linux the app's executable is the new
version's by then, so an app can start its helper processes on it early.

Sparkle asks on the second launch whether to check automatically: apps
that want to ask set `DisableAutomaticChecks` and call `SetAutomaticChecks`
with the answer.

The state file also holds a random installation ID, which the plugin sends
as `installation_id` with update checks for the server's telemetry.

## Languages

The window speaks the user's language (`App.Locale`) when the plugin has
it: English, Chinese (Simplified and Traditional), Dutch, French, German,
Italian, Japanese, Korean, Polish, Portuguese (Brazil), Russian, Spanish,
Turkish and Ukrainian, with their decimal marks and units ("1,5 Mo").
Other languages get English. `Language` picks one, such as the language the
app itself shows, and `Strings` changes texts or adds languages, by language
tag; the fields an app leaves empty keep the plugin's texts:

```go
iuf.Use(express.New(express.Options{
	BaseURL:  "https://api.solian.app/express",
	Product:  "00000000-0000-0000-0000-000000000000",
	Language: settings.Language, // "" follows the system
	Strings: map[string]express.Strings{
		"en": {Install: "Update Now"},
		"sv": {Title: "Programuppdatering", Install: "Installera uppdatering" /* … */},
	},
}))
```

A window speaks the language the app shows when its check begins, and keeps
it while it is open. After `App.SetLocale`, or a change of the user's
languages while the app follows them, the next window takes the new one, as
does an item that `MenuItem` returns then: an app that rebuilds its menu in
`App.OnLocaleChanged` gets "Check for Updates…" in the new language.

Some texts are formats, such as `AvailableMessage`, whose arguments are the
app's name, the new version and the running one: indexed verbs (`%[2]s`)
let a language order them. `iuf.Use` fails when a format does not fit its
arguments. `go doc src.solsynth.dev/islandui/iuf/plugins/express.Strings` lists
the texts and the arguments of the formats.

Languages written from right to left, such as Arabic and Hebrew, get a
mirrored window, and release notes take the direction of the language
they are written in.

## Your own HTTP client

`express.SetHTTPClient` gives the plugin's requests (and `iuf.Updater`'s,
which share the downloader) the app's HTTP client, as for a corporate proxy
or CA roots; see [your own HTTP client](../updates.md#your-own-http-client).

## Your own update UI

The window is one way to offer updates. For an interface of your own, such
as a banner in the app's page or a mobile settings view, use `iuf.Updater`
instead of the plugin: see
[your own update UI](../updates.md#your-own-update-ui).
`express.LocalizedStrings(locale)` returns the plugin's built-in `Strings`
matching `locale` (falling back to English), without registering the plugin,
so custom views can reuse the same translations.

## Publishing from GitHub Actions

[Publishing to Solsynth Express](../github-actions.md#publishing-to-solsynth-express)
has a workflow that builds every platform on a tag, uploads the update
archives with `iuf publish --platform express`, and publishes the release.
