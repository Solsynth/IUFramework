(function () {
  var hasOwn = Object.prototype.hasOwnProperty;

  // __frag is what JSX fragments call: it returns its children as a value
  // the renderer walks.
  globalThis.__frag = function () {
    var children = Array.prototype.slice.call(arguments);
    if (children.length === 0) return undefined;
    if (children.length === 1) return children[0];
    return children;
  };

  // __if and __each are compiled control flow; the renderer binds them to
  // IUF's Show and For.
  globalThis.__if = function (when, then, otherwise) {
    return { $iuf: "if", when: when, then: then, else: otherwise };
  };
  globalThis.__each = function (of, row, key) {
    return { $iuf: "each", of: of, row: row, key: key };
  };

  function isEvent(name) {
    return (
      name.length > 2 &&
      name.slice(0, 2) === "on" &&
      name.charCodeAt(2) >= 65 &&
      name.charCodeAt(2) <= 90
    );
  }

  // __jsx is what compiled JSX calls. A string tag is a host element; a
  // function is a component, called with props whose changing values are
  // getters (the compiler wraps them in thunks) and children attached.
  globalThis.__jsx = function (tag, props, ...children) {
    if (typeof tag === "string") {
      return { $iuf: "host", tag: tag, props: props || {}, children: children };
    }
    if (typeof tag !== "function") {
      throw new TypeError("iuf tsx: <" + String(tag) + "> is not a component");
    }
    var p = {};
    if (props) {
      for (var k in props) {
        if (!hasOwn.call(props, k)) continue;
        if (isEvent(k) || k === "key" || k === "ref") {
          p[k] = props[k];
        } else if (typeof props[k] === "function") {
          Object.defineProperty(p, k, {
            get: props[k],
            enumerable: true,
            configurable: true,
          });
        } else {
          p[k] = props[k];
        }
      }
    }
    if (children.length === 1) p.children = children[0];
    else if (children.length > 1) p.children = children;
    return globalThis.__iuf_call(tag, p);
  };
})();
