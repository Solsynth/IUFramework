# express

The update window of [IUF](https://src.solsynth.dev/islandui/iuf) apps
distributed by Solsynth Express (DistributionCenter), in the manner of
Sparkle: it checks the app's product on the distribution server in the
background, shows the release notes of a new version and offers to install
it, skip it or remind the user later, downloads the release's artifact for
the platform with a progress bar, verifies its SHA-256 digest and offers to
relaunch the app into it. It is all Go, with no npm package.

```go
import "src.solsynth.dev/islandui/iuf/plugins/express"

iuf.Use(express.New(express.Options{
	BaseURL: "https://api.solian.app/express", // the distribution API
	Product: "00000000-0000-0000-0000-000000000000", // the product UUID
	// Channel: "stable", // the default
}))
```

and "Check for Updates…" in the app's menu:

```go
{Label: "My App", Submenu: []*iuf.MenuItem{
	{Role: iuf.RoleAbout},
	express.MenuItem(),
	iuf.Separator(),
	{Role: iuf.RoleQuit},
}},
```

Its window is drawn in native UI, so it needs no webview.

It checks `GET {BaseURL}/products/{Product}/update`, and installs the
published artifact of the release whose `platform` and `architecture` match
the running machine (`macos`, `windows`, `linux`, and `arm64`, `amd64` by
default; `universal` serves every architecture; `Options.Platform` and
`Options.Architecture` select another vocabulary). The artifact's `size` and
`sha256` from the distribution API verify the download; the plugin does not
check an IUF update signature. Publish the update archives with `iuf publish
--platform express` (see the plugin's documentation).

It speaks the user's language (English, Chinese, Dutch, French, German,
Italian, Japanese, Korean, Polish, Portuguese, Russian, Spanish, Turkish,
Ukrainian), and `Options.Strings` changes its texts or adds languages.

The app is built with `iuf build` (with `updates` in iuf.config.ts, which
writes the platform archive the plugin installs). [The plugin's
documentation](https://src.solsynth.dev/islandui/iuf/blob/main/docs/plugins/express.md)
lists the options, the languages and the preferences
(`SetAutomaticChecks`, `SetAutomaticDownloads`, and `OnChange` to hear
them change) apps can offer.
