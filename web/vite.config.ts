import { defineConfig, loadEnv } from "vite";
import react from "@vitejs/plugin-react";

// `base` defaults to "/algo-tom/" (this repo's GitHub Pages path) but can be
// overridden via VITE_BASE so forks and renames need no source change — the
// deploy workflow sets it from `github.event.repository.name`.
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), "VITE_");

  return {
    plugins: [react()],
    base: env.VITE_BASE || "/algo-tom/",
  };
});
