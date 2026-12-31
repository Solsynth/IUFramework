# automation

Drive a running [IUF](https://src.solsynth.dev/islandui/iuf) app from another
process, as end-to-end test runners and agents do: list its windows and trays, read
the elements of their native UI with the app's keys, act on them, send
pointer, wheel, key and text input, choose application and tray menu items, evaluate scripts in
pages, capture windows, and wait for them to settle. One protocol on
macOS, Linux and Windows: newline-delimited JSON over a Unix domain
socket that only the user can open.

```go
import _ "src.solsynth.dev/islandui/iuf/plugins/automation"
```

```sh
IUF_AUTOMATION=/tmp/app.sock ./app
echo '{"id": 1, "method": "windows"}' | socat - UNIX-CONNECT:/tmp/app.sock
```

Agents drive it with `iuf automation`, a command line client with
compact snapshots, short refs and diffs once the UI settled, whose guide
it prints:

```sh
go install src.solsynth.dev/islandui/iuf/cmd/iuf
iuf automation skills
iuf automation list
iuf automation open --pid 1234 # use the PID from list
```

Start a desktop app without `IUF_AUTOMATION` to find it with `list`.
An explicit socket stays out of discovery. Builds without the
inspector (`-tags iuf_noinspector`, the release builds of `iuf build`)
leave it out. See [the documentation](../../docs/plugins/automation.md).
