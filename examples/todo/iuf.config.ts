import { defineConfig } from "iuf-cli";

export default defineConfig({
  name: "Todo",
  identifier: "dev.iuf.todo",
  version: "1.0.0",
  devUrl: "http://localhost:5173",
  devCommand: "bun run dev:web",
  buildCommand: "bun run build:web",
  frontendDist: "dist",
  bindings: "src/iuf.ts",
  out: "build",
});
