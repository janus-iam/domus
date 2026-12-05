import "allo-font";
import "../css/app.css";

import { createInertiaApp, router } from "@inertiajs/react";

void createInertiaApp({
  title: (title) => (title ? `${title} — Janus Domus` : "Janus Domus"),
  serverHead: true,
  progress: {
    color: "#003399",
  },
});

if (import.meta.env.DEV && typeof document !== "undefined") {
  document.addEventListener("laravel:restarted", (event) => {
    event.preventDefault();
    router.reload();
  });
}
