---
name: iuf-skills
description: Use for any work on this IUF app (src.solsynth.dev/islandui/iuf) - changing or fixing its UI, windows and Go code, upgrading IUF, writing native modules in Swift, Kotlin, Rust or Zig, or inspecting and driving the running app. Loads the guidance for the task from the IUF CLI the app pins.
---

# IUF skills

The IUF CLI carries its guidance for agents, matching its version. Run
it from the app's module directory, as the first of these that works:

```sh
go tool iuf skills                          # the module declares the CLI as a tool
./node_modules/.bin/iuf skills              # a project with a web frontend
go run src.solsynth.dev/islandui/iuf/cmd/iuf skills   # any module that requires IUF
```

Each runs the CLI of the IUF version in `go.mod` (or `package.json`), so
the guidance follows the app's upgrades. `skills` lists what there is, each
with when to use it. Read the one the task needs, and only that one, with
the same command: `go tool iuf skills get maintenance`, say.
