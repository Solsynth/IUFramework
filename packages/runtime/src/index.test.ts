import { afterEach, expect, test } from "bun:test";
import { currentLocale } from "./i18n";
import {
  Channel,
  Source,
  bind,
  call,
  currentWindow,
  direction,
  event,
  isCallError,
  isIUF,
  locale,
  on,
  onDocumentReload,
  onDocumentState,
  onFileDrop,
  onLocaleChange,
  onPreferences,
  onWindowActive,
  preferences,
  runtime,
  windowActive,
  type DocumentState,
  type FileDrop,
  type Runtime,
  type ThemePreferences,
} from "./index";
import type { CallOptions } from "./types";

const calls: [string, unknown[]][] = [];
const listeners = new Map<string, (payload: unknown) => void>();

const fake: Runtime = {
  call: async <T>(method: string, ...args: unknown[]) => {
    calls.push([method, args]);
    if (method === "Svc.Fail") {
      const err = new Error("boom") as Error & { method: string };
      err.name = "CallError";
      err.method = method;
      throw err;
    }
    return method as T;
  },
  callWith: async <T>(method: string, args: unknown[], options?: CallOptions) => {
    calls.push([method, args]);
    if (options?.signal?.aborted) throw options.signal.reason;
    return method as T;
  },
  channel: <T>(onmessage?: (value: T) => void) =>
    ({ onmessage, onclose: null, closed: false, close() {}, [Symbol.asyncIterator]: () => ({}) }) as unknown as Channel<T>,
  source: <T>() => ({ send: async () => {}, close() {}, closed: false }) as unknown as Source<T>,
  on: (name, listener) => {
    listeners.set(name, listener as (payload: unknown) => void);
    return () => listeners.delete(name);
  },
  once: (name, listener) => {
    listeners.set(name, listener as (payload: unknown) => void);
    return () => listeners.delete(name);
  },
  platform: "darwin",
  windowId: 1,
  version: "0.1.0",
  preferences: { accent: null, reduceMotion: false, reduceTransparency: true, highContrast: false, textScale: 1 },
  locale: "en",
  dir: "ltr",
  windowActive: false,
  window: {
    minimize: () => fake.call("iuf:window.Minimize"),
    maximize: () => fake.call("iuf:window.Maximize"),
    unmaximize: () => fake.call("iuf:window.Unmaximize"),
    toggleMaximize: () => fake.call("iuf:window.ToggleMaximize"),
    isMaximized: () => fake.call("iuf:window.IsMaximized"),
    isMinimized: () => fake.call("iuf:window.IsMinimized"),
    toggleFullScreen: () => fake.call("iuf:window.ToggleFullScreen"),
    setFullScreen: (on) => fake.call("iuf:window.SetFullScreen", on),
    isFullScreen: () => fake.call("iuf:window.IsFullScreen"),
    close: () => fake.call("iuf:window.Close"),
    setTitle: (title) => fake.call("iuf:window.SetTitle", title),
    focus: () => fake.call("iuf:window.Focus"),
    isFocused: () => fake.call("iuf:window.IsFocused"),
    setSize: (width, height) => fake.call("iuf:window.SetSize", width, height),
    setPosition: (x, y) => fake.call("iuf:window.SetPosition", x, y),
    center: () => fake.call("iuf:window.Center"),
    setAlwaysOnTop: (on) => fake.call("iuf:window.SetAlwaysOnTop", on),
    isAlwaysOnTop: () => fake.call("iuf:window.IsAlwaysOnTop"),
    getBounds: () => fake.call("iuf:window.GetBounds"),
  },
};

afterEach(() => {
  delete (globalThis as { __iuf?: unknown }).__iuf;
  delete (globalThis as { iuf?: Runtime }).iuf;
  calls.length = 0;
  listeners.clear();
});

test("outside IUF", async () => {
  expect(isIUF()).toBe(false);
  expect(() => runtime()).toThrow("runtime not found");
  await expect(call("Svc.Method")).rejects.toThrow("runtime not found");
});

test("a page can use window.iuf for its own object with a custom runtime name", async () => {
  const page = globalThis as { __iuf?: { runtime: Runtime }; iuf?: unknown };
  page.__iuf = { runtime: fake };
  expect(isIUF()).toBe(true);
  page.iuf = { locale: "fr" };
  expect(runtime()).toBe(fake);
  expect(currentLocale()).toBe(fake.locale);
  expect(await call<string>("Svc.Method")).toBe("Svc.Method");
});

test("delegates to window.iuf", async () => {
  (globalThis as { iuf?: Runtime }).iuf = fake;
  expect(isIUF()).toBe(true);
  expect(await call<string>("Svc.Method", 1, "a")).toBe("Svc.Method");
  expect(calls).toEqual([["Svc.Method", [1, "a"]]]);

  const got: unknown[] = [];
  const off = event<{ n: number }>("tick").on((p) => got.push(p.n));
  listeners.get("tick")?.({ n: 7 });
  off();
  expect(got).toEqual([7]);
  expect(listeners.has("tick")).toBe(false);

  on("other", () => {});
  expect(listeners.has("other")).toBe(true);

  await currentWindow.setTitle("Hi");
  expect(calls.at(-1)).toEqual(["iuf:window.SetTitle", ["Hi"]]);

  await currentWindow.setSize(800, 600);
  expect(calls.at(-1)).toEqual(["iuf:window.SetSize", [800, 600]]);

  await currentWindow.setPosition(10, 20);
  expect(calls.at(-1)).toEqual(["iuf:window.SetPosition", [10, 20]]);

  await currentWindow.setAlwaysOnTop(true);
  expect(calls.at(-1)).toEqual(["iuf:window.SetAlwaysOnTop", [true]]);

  // A length of no whole DIP is rounded by the bridge, which the bridge's
  // own tests pin; this one forwards what it is given.
  await currentWindow.setSize(600.5, 400.4);
  expect(calls.at(-1)).toEqual(["iuf:window.SetSize", [600.5, 400.4]]);

  await currentWindow.getBounds();
  expect(calls.at(-1)).toEqual(["iuf:window.GetBounds", []]);

  const err = await call("Svc.Fail").catch((e: unknown) => e);
  expect(isCallError(err)).toBe(true);
  expect(isCallError(new Error("other"))).toBe(false);
});

test("bind and with", async () => {
  (globalThis as { iuf?: Runtime }).iuf = fake;
  const greet = bind<[string], string>("Greeter.Greet", (name: string) => [name]);
  expect(await greet("Ada")).toBe("Greeter.Greet");
  expect(calls).toEqual([["Greeter.Greet", ["Ada"]]]);

  // The options of the call go with the arguments.
  const ac = new AbortController();
  expect(await greet.with({ signal: ac.signal })("Ada")).toBe("Greeter.Greet");
  expect(calls.at(-1)).toEqual(["Greeter.Greet", ["Ada"]]);

  // A signal that is aborted already rejects the call.
  const aborted = new AbortController();
  aborted.abort("no time");
  await expect(greet.with({ signal: aborted.signal })("Ada")).rejects.toBeDefined();
});

test("Channel", () => {
  expect(() => new Channel()).toThrow("runtime not found");
  (globalThis as { iuf?: Runtime }).iuf = fake;
  const fn = (n: number) => n;
  const ch = new Channel<number>(fn);
  expect(ch.onmessage).toBe(fn);
  expect(ch.closed).toBe(false);
});

test("onFileDrop", () => {
  (globalThis as { iuf?: Runtime }).iuf = fake;
  const got: FileDrop[] = [];
  const off = onFileDrop((d) => got.push(d));
  listeners.get("iuf:file-drop")?.({ paths: ["/tmp/a.txt"], x: 10, y: 20 });
  expect(got).toEqual([{ paths: ["/tmp/a.txt"], x: 10, y: 20 }]);
  off();
  expect(listeners.has("iuf:file-drop")).toBe(false);
});

test("onDocumentState and onDocumentReload", () => {
  (globalThis as { iuf?: Runtime }).iuf = fake;
  const states: DocumentState[] = [];
  let reloads = 0;
  const off = onDocumentState((s) => states.push(s));
  const offReload = onDocumentReload(() => reloads++);
  const state = { name: "a.md", path: "/tmp/a.md", edited: true, readOnly: false, conflict: false, deleted: false };
  listeners.get("iuf:document-state")?.(state);
  listeners.get("iuf:document-reload")?.({});
  expect(states).toEqual([state]);
  expect(reloads).toBe(1);
  off();
  offReload();
  expect(listeners.has("iuf:document-state")).toBe(false);
  expect(listeners.has("iuf:document-reload")).toBe(false);
});

test("preferences and onPreferences", () => {
  (globalThis as { iuf?: Runtime }).iuf = fake;
  expect(preferences()).toEqual(fake.preferences);
  const got: ThemePreferences[] = [];
  const off = onPreferences((p) => got.push(p));
  const changed = { accent: "#ff8000", reduceMotion: true, reduceTransparency: false, highContrast: false, textScale: 1.25 };
  listeners.get("iuf:preferences")?.(changed);
  expect(got).toEqual([changed]);
  off();
  expect(listeners.has("iuf:preferences")).toBe(false);
});

test("windowActive and onWindowActive", () => {
  (globalThis as { iuf?: Runtime }).iuf = fake;
  expect(windowActive()).toBe(false);
  const got: boolean[] = [];
  const off = onWindowActive((a) => got.push(a));
  listeners.get("iuf:window-active")?.(true);
  expect(got).toEqual([true]);
  off();
  expect(listeners.has("iuf:window-active")).toBe(false);
});

test("locale, direction and onLocaleChange", () => {
  (globalThis as { iuf?: Runtime }).iuf = fake;
  expect(locale()).toBe("en");
  expect(direction()).toBe("ltr");
  const got: [string, string][] = [];
  const off = onLocaleChange((tag, dir) => got.push([tag, dir]));
  listeners.get("iuf:locale")?.({ locale: "ar", dir: "rtl" });
  expect(got).toEqual([["ar", "rtl"]]);
  off();
  expect(listeners.has("iuf:locale")).toBe(false);
});
