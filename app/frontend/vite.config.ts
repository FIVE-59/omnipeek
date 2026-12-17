import { defineConfig } from "vite";
import wails from "@wailsio/runtime/plugins/vite";
import { resolve } from "node:path";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL(".", import.meta.url));

// https://vitejs.dev/config/
export default defineConfig({
  server: {
    host: "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
  },
  build: {
    rollupOptions: {
      input: {
        main: resolve(root, "index.html"),
        settings: resolve(root, "settings.html"),
        traymenu: resolve(root, "traymenu.html"),
        epub: resolve(root, "epub.html"),
        model: resolve(root, "model.html"),
        docx: resolve(root, "docx.html"),
        sheet: resolve(root, "sheet.html"),
        md: resolve(root, "md.html"),
        mermaid: resolve(root, "mermaid.html"),
        graphviz: resolve(root, "graphviz.html"),
        lottie: resolve(root, "lottie.html"),
      },
    },
  },
  plugins: [wails("./bindings")],
});
