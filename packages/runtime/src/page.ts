import type { Runtime } from "./types";

/** Older bridges and test doubles expose only window.iuf. */
export function pageRuntime(): Runtime | undefined {
  const page = globalThis as { __iuf?: { runtime?: Runtime }; iuf?: Runtime };
  return page.__iuf?.runtime ?? page.iuf;
}
