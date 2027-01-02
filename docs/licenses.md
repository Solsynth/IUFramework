# Open-source licenses

Package `src.solsynth.dev/islandui/iuf/licenses` collects and serves
open-source license notices for an IUF application. It uses only the Go
standard library and works on desktop, mobile, and WebAssembly targets.

## Generating license texts

Go embeds module paths and versions in every binary
(`runtime/debug.ReadBuildInfo`), but not the license files themselves. Run
`iuf licenses` to collect the license texts of every Go module compiled into
your app into a JSON file you can embed:

```sh
iuf licenses -o assets/licenses.json
```

Or configure the output path in `iuf.json` so `iuf build` and `iuf publish`
refresh it automatically (only rewriting the file when its contents change):

```json
{
  "licenses": "assets/licenses.json"
}
```

Pass additional flags as needed:

- `-o <file>` — output JSON path (defaults to `licenses` in `iuf.json`, or `licenses.json`)
- `-goos <os>` / `-goarch <arch>` — target platform passed to `go list`

## Registering and reading notices

Embed the generated JSON and register it during startup (along with any
bundled fonts, icons, or other assets):

```go
package assets

import (
	_ "embed"

	"src.solsynth.dev/islandui/iuf/licenses"
)

//go:embed licenses.json
var licenseJSON []byte

func RegisterLicenses() {
	if err := licenses.RegisterJSON(licenseJSON); err != nil {
		panic(err)
	}
	licenses.Register(licenses.Entry{
		Name:    "Nunito",
		License: "OFL-1.1",
		URL:     "https://github.com/googlefonts/nunito",
	})
}
```

Then read the merged list in your About or Open Source Licenses screen:

```go
entries := licenses.All()                 // BuildInfo() merged with Register/RegisterJSON
filtered := licenses.Search(entries, q)   // case-insensitive match on Name, Version, License
```

Apps that do not call `iuf licenses` or `RegisterJSON` still receive every Go
module dependency compiled into the binary via `licenses.BuildInfo()`.
