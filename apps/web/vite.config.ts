import { defineConfig, loadEnv } from "vite";
import vue from "@vitejs/plugin-vue";

export default defineConfig(({ mode }) => ({
  plugins: [vue()],
  server: {
    ws: mode === "test" ? false : undefined,
    host: "127.0.0.1",
    port: 18101,
    strictPort: true,
    proxy: {
      "/api": loadEnv(mode, ".", "CAMPUSOS_DEV_API_").CAMPUSOS_DEV_API_SERVICE === "api"
        ? "http://api:18100" : "http://127.0.0.1:18100",
    },
  },
}));
