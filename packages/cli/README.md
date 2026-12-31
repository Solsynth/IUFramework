# iuf-cli

The `iuf` command line tool of [IUF](https://src.solsynth.dev/islandui/iuf), the
desktop app framework for Go whose windows show web pages, in the system
webview, or native UI written in Go, as prebuilt binaries for macOS, Linux
and Windows (arm64 and x64).

Create a project, which depends on iuf-cli and runs it from its scripts:

```sh
bunx iuf-cli init my-app    # or: npx iuf-cli init my-app
cd my-app
bun run dev                  # iuf dev: the app with live reload
bun run build                # iuf build: the packaged app
```

In a project that depends on iuf-cli, `bunx iuf <command>` runs its
`iuf`. Or install it globally with `npm install -g iuf-cli`. The commands
are those of the CLI installed with Go
(`go install src.solsynth.dev/islandui/iuf/cmd/iuf@v1.0.0-beta.19`): `init`, `dev`,
`build`, `generate`, `skills`, `install-skills`, `keygen` and `doctor`. Building apps
still needs [Go](https://go.dev/dl/), which compiles them.

Outside such a project, run `bunx iuf-cli` or `npx iuf-cli` rather than
`bunx iuf`: npm has an unrelated package named iuf.

## How it works

Each platform's binary is in a package of its own, such as
`@islandui/iuf-cli-darwin-arm64`, which iuf-cli lists as an optional dependency:
package managers install only the one that matches the machine. The `iuf`
command then runs that binary. Set `IUF_CLI_BINARY` to the path of another
build of the CLI to use it instead.

## iuf.config.ts

`defineConfig` types the configuration of a project, `iuf.config.ts`:

```ts
import { defineConfig } from "iuf-cli";

export default defineConfig({
  name: "My App",
  identifier: "com.example.myapp",
  devUrl: "http://localhost:5173",
});
```

## The binary

From JavaScript, `binaryPath()` returns the path of the binary:

```ts
import { binaryPath } from "iuf-cli";

Bun.spawnSync([binaryPath(), "generate"]);
```
