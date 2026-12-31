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
      function App() {
        const count = (0, import_iuf.signal)(0);
        return /* @__PURE__ */ __jsx(import_iuf.Column, { class: () => "w-full h-full items-center justify-center gap-4 p-4" }, __jsx(import_iuf.Text, { class: () => "text-5xl font-bold" }, () => count()), __jsx(import_iuf.Row, { class: () => "gap-2" }, __jsx(import_iuf.Button, { onClick: () => count.update((n) => n - 1) }, "−"), __jsx(import_iuf.Button, { onClick: () => count.set(0), disabled: () => count() === 0 }, "Reset"), __jsx(import_iuf.PrimaryButton, { onClick: () => count.set(count() + 1) }, "+")), __jsx(import_iuf.Text, { class: () => "text-xs text-muted" }, "Written in TSX · rendered by IUF"));
      }
    }
  });
  return require_App();
})();
