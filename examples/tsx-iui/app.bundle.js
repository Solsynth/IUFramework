var __iuf_exports = (() => {
  var __getOwnPropNames = Object.getOwnPropertyNames;
  var __require = /* @__PURE__ */ ((x) => typeof require !== "undefined" ? require : typeof Proxy !== "undefined" ? new Proxy(x, {
    get: (a, b) => (typeof require !== "undefined" ? require : a)[b]
  }) : x)(function(x) {
    if (typeof require !== "undefined") return require.apply(this, arguments);
    throw Error('Dynamic require of "' + x + '" is not supported');
  });
  var __commonJS = (cb, mod) => function __require2() {
    try {
      return mod || (0, cb[__getOwnPropNames(cb)[0]])((mod = { exports: {} }).exports, mod), mod.exports;
    } catch (e) {
      throw mod = 0, e;
    }
  };

  // app:App.tsx
  var require_App = __commonJS({
    "app:App.tsx"(exports, module) {
      var __defProp = Object.defineProperty;
      var __getOwnPropDesc = Object.getOwnPropertyDescriptor;
      var __getOwnPropNames2 = Object.getOwnPropertyNames;
      var __hasOwnProp = Object.prototype.hasOwnProperty;
      var __export = (target, all) => {
        for (var name in all)
          __defProp(target, name, { get: all[name], enumerable: true });
      };
      var __copyProps = (to, from, except, desc) => {
        if (from && typeof from === "object" || typeof from === "function") {
          for (let key of __getOwnPropNames2(from))
            if (!__hasOwnProp.call(to, key) && key !== except)
              __defProp(to, key, { get: () => from[key], enumerable: !(desc = __getOwnPropDesc(from, key)) || desc.enumerable });
        }
        return to;
      };
      var __toCommonJS = (mod) => __copyProps(__defProp({}, "__esModule", { value: true }), mod);
      var App_exports = {};
      __export(App_exports, {
        App: () => App
      });
      module.exports = __toCommonJS(App_exports);
      var import_iuf = __require("iuf");
      var import_iui = __require("iui");
      var pages = [
        { key: "overview", label: "Overview", icon: "grid" },
        { key: "blueprint", label: "Blueprint", icon: "sliders" },
        { key: "about", label: "About", icon: "compass" }
      ];
      var highlights = [
        { key: "native", icon: "plug", tone: "primary", title: "Native by IUF" },
        { key: "tokens", icon: "highlight", tone: "success", title: "Design tokens" },
        { key: "reactive", icon: "refresh", tone: "info", title: "Signals drive updates" }
      ];
      function Card(props) {
        return /* @__PURE__ */ __jsx(import_iuf.Box, { style: () => ({ background: "cardBg", borderRadius: 18, padding: 18, gap: 12, width: "fill" }) }, __jsx(import_iuf.Text, { style: () => ({ fontSize: 15, fontWeight: 600, color: "baseContent" }) }, () => props.title), () => props.children);
      }
      function App() {
        const page = (0, import_iuf.signal)("overview");
        const count = (0, import_iuf.signal)(0);
        const starred = (0, import_iuf.signal)(false);
        const navItems = () => pages.map((p) => ({
          key: p.key,
          label: p.label,
          icon: p.icon,
          active: page() === p.key
        }));
        const selectPage = (e) => page.set(e.key);
        return /* @__PURE__ */ __jsx(import_iui.Frame, { title: () => "IslandUI × TSX", rail: () => (() => /* @__PURE__ */ __jsx(import_iui.NavRail, { items: () => navItems(), onSelect: selectPage, footer: () => (() => /* @__PURE__ */ __jsx(import_iuf.Column, { style: () => ({ alignItems: "center", gap: 8 }) }, __jsx(import_iui.AppMark, { name: () => "Solar Network", size: () => 30 }), __jsx(import_iui.UserAvatar, { name: () => "Ada Lovelace", size: () => "sm" }))) })), content: () => (() => /* @__PURE__ */ __jsx(import_iui.ScrollView, { extent: () => 28, color: () => "base100", style: () => ({ width: "fill", height: "fill", background: "base100" }) }, __jsx(import_iuf.Column, { style: () => ({ padding: 26, gap: 18, alignItems: "start" }) }, __jsx(import_iuf.Row, { style: () => ({ width: "fill", alignItems: "center", justifyContent: "space-between", gap: 12 }) }, __jsx(import_iui.BrandLockup, { name: () => "Solar Network", tagline: () => "console", icon: () => "compass" }), __jsx(import_iuf.Row, { style: () => ({ alignItems: "center", gap: 8 }) }, __jsx(import_iui.Chip, { label: () => "TSX" }), __jsx(import_iui.Chip, { label: () => "IslandUI" }), __jsx(import_iui.IconButton, { label: () => "Star", icon: () => starred() ? "check" : "boost", variant: () => "ghost", onClick: () => starred.set(!starred()) }))), __if(() => page() === "overview", () => __jsx(import_iuf.Column, { style: () => ({ width: "fill", gap: 16, alignItems: "start" }) }, __jsx(import_iui.Note, { tone: () => starred() ? "success" : "info", text: () => starred() ? "Starred with a blueprint IconButton" : "A console written in JSX, drawn by IUF's native UI" }), __jsx(import_iuf.Row, { style: () => ({ gap: 10, alignItems: "center" }) }, __jsx(import_iui.Button, { variant: () => "primary", onClick: () => count.set(count() + 1) }, () => "Pressed " + count()), __jsx(import_iui.Button, { variant: () => "outline", disabled: () => count() === 0, onClick: () => count.set(0) }, "Reset"), __jsx(import_iui.PillButton, { label: () => "Pill action", icon: () => "party", onClick: () => count.update((n) => n + 10) })), __jsx(import_iui.HScroll, { extent: () => 18, gap: () => 12, paddingX: () => 2, paddingY: () => 4 }, __each(() => highlights, (item) => /* @__PURE__ */ __jsx(import_iuf.Box, { style: () => ({ minWidth: 190, background: "cardBg", borderRadius: 16, padding: 16, gap: 10 }) }, __jsx(import_iui.IconTile, { icon: () => item.icon, tone: () => item.tone }), __jsx(import_iuf.Text, { style: () => ({ fontWeight: 600, color: "baseContent" }) }, () => item.title)), (item) => item.key)))), __if(() => page() === "blueprint", () => __jsx(import_iuf.Column, { style: () => ({ width: "fill", gap: 16, alignItems: "start" }) }, __jsx(Card, { title: () => "Blueprint components from JSX" }, __jsx(import_iuf.Row, { style: () => ({ gap: 8, wrap: true }) }, __jsx(import_iui.Chip, { label: () => "Clicks: " + count() }), __jsx(import_iui.Chip, { label: () => starred() ? "Starred" : "Not starred" })), __jsx(import_iui.Markdown, { content: () => "**IslandUI blueprint** in TSX: `Frame`, `NavRail`, `Note`, `IconButton`, `Markdown` and more, rendered over IUF's `ui` elements with `iui` color tokens.", fontSize: () => 14 })), __jsx(import_iui.EmptyState, { icon: () => "tools", title: () => "Nothing else yet", body: () => "Pick another page in the rail.", actionLabel: () => "Back to overview", onAction: () => page.set("overview") }))), __if(() => page() === "about", () => __jsx(Card, { title: () => "About this example" }, __jsx(import_iuf.Text, { style: () => ({ color: "dim", lineHeight: 1.5 }) }, "The window's whole interface is TSX compiled with IUF's bundler and mounted with the JSX dialect. The iui module comes from blueprints/iui/tsx, so the blueprint's buttons, notes, avatars, rail and markdown render as native IUF elements."), __jsx(import_iuf.Row, { style: () => ({ gap: 8, alignItems: "center" }) }, __jsx(import_iui.UserAvatar, { name: () => "Ada Lovelace", size: () => "md" }), __jsx(import_iui.AppMark, { name: () => "Solar Network", shape: () => "round", size: () => 32 }), __jsx(import_iuf.Text, null, () => "Count is " + count()))))))) });
      }
    }
  });
  return require_App();
})();
