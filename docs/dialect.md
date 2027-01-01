# Dialects

A dialect is an interpreted language whose programs render IUF native UI:
the app ships an interpreter and a bundle of code, and the code builds the
same elements, signals and styles a Go app does. Package `dialect` is the
host shared by dialects; each language lives under `dialect/`:

- `dialect/tsx`: TypeScript/TSX bundled with esbuild's Go API and run on a
  pure-Go JavaScript engine ([docs/tsx.md](tsx.md)).

## The host

```go
package dialect

type Runtime interface {
	Snapshot() map[string]any
	Mount(restore map[string]any)
}

type Loader func(code string) (Runtime, error)

func New(load Loader, code string) *Host
func (h *Host) View() func()
func (h *Host) Push(code string)
func (h *Host) WatchFile(path string)
```

A language module implements `Runtime` for one loaded program and a
`Loader` that builds one from code. `Host.View` returns a view function
for `ui.View`: it mounts the program in an error boundary, and on `Push`
(or a change to a `WatchFile` bundle) loads the new code, asks the old
runtime for `Snapshot`, and mounts the new runtime with that state. A
loader error, a mount panic or a render panic shows the error in place of
the program, hidden behind the boundary, and the next push recovers with
the state from before the failure.

`Push` is safe from any goroutine. It is the code-push path: an app can
fetch and verify a new bundle itself, then hand it to the host; `dialect`
does no network fetch, signature check or sandboxing. `WatchFile` is the
development path: `iuf dev` writes the compiled bundle and names it in
`IUF_DIALECT_BUNDLE` (`DevBundleEnv`), which the dialect reads.

State crosses reloads as JSON-like Go values (`nil`, `bool`, `string`,
numbers, `[]any`, `map[string]any`). A language runtime maps its own state
onto stable keys and seeds new state from `restore` in `Mount`; values
outside that data model stay at the initial value the new code gives.

Each dialect packages its interpreter separately so apps that do not import
a dialect link neither it nor the host. Adding a language means adding
`dialect/<language>` implementing `Runtime` and exposing a host or view;
the language needs its own parser, bundler if any, and element/signal
bridge to package `ui`.
