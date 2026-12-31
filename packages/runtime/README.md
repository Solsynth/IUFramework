# iuf-runtime

Typed access to the runtime of [IUF](https://src.solsynth.dev/islandui/iuf) apps,
for their web frontends.

IUF injects its runtime into every page of an app as `window.iuf`. This
package gives it types and imports. The client that `iuf generate` writes
for your bound Go services is built on it, so you mostly use that:

```ts
import { Greeter, events } from "./iuf"; // generated

const greeting = await Greeter.greet("Ada");
events.tick.on((time) => console.log(time));
```

Use the package directly for the window and the platform:

```ts
import { currentWindow, isCallError, isIUF, runtime } from "iuf-runtime";

if (isIUF() && runtime().platform === "darwin") {
  document.body.classList.add("mac");
}
await currentWindow.toggleMaximize();
```

A Go method that streams values through a `*iuf.Channel[T]` parameter takes
a `Channel` in its place:

```ts
import { Channel } from "iuf-runtime";

const lines = new Channel<string>();
const done = Shell.tail("ls -R", lines);
for await (const line of lines) console.log(line);
await done;
```

A Go method that receives values through a `*iuf.Source[T]` parameter takes
a `Source` in its place, which the page fills and closes:

```ts
import { Source } from "iuf-runtime";

const data = new Source<string>(); // a Go []byte crosses as base64
const done = Files.save("report.bin", data);
for (const chunk of chunks) await data.send(btoa(chunk));
data.close();
await done;
```

A Go method returning an error rejects with a `CallError` (see
`isCallError`). Outside an IUF window, e.g. when the dev server is opened in a
browser, calls reject and `isIUF()` is false.

`iuf-runtime/i18n` formats the messages of the app's catalogs in its pages,
as package `i18n` does in Go: messages of ICU MessageFormat, with the plural
rules, numbers and dates of `Intl`. `iuf generate` writes a typed module of
the catalogs next to the client (`locales.ts`) on top of it:

```ts
import { messages } from "./locales"; // generated

status.textContent = messages.filesSelected(3); // "3 files selected"
```

`formatMessage(locale, message, args)` formats a message of your own.
