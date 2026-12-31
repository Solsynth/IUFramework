import { defineConfig } from "vite";

export default defineConfig({
  server: {
    // The app loads this address during `iuf dev` (devUrl in iuf.json).
    port: 5173,
    strictPort: true,
    // The development app and the packaged builds are not the page's.
    watch: { ignored: ["**/.iuf/**", "**/build/**"] },
  },
});
