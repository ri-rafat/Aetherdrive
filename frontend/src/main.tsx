import React from "react";
import ReactDOM from "react-dom/client";
import App from "./App";
import PublicSharePage from "./features/publicShare/PublicSharePage";
import { ErrorBoundary } from "./components/ErrorBoundary";
// Self-hosted Plus Jakarta Sans (woff2 bundled by Vite, zero external CDN).
import "@fontsource/plus-jakarta-sans/400.css";
import "@fontsource/plus-jakarta-sans/500.css";
import "@fontsource/plus-jakarta-sans/600.css";
import "@fontsource/plus-jakarta-sans/700.css";
import "./styles/tokens.css";
import "./styles/index.css";
import "./styles/auth.css";
import { initPWA, registerServiceWorker } from "./utils/pwa";

// Phase 11C: capture install prompt + register the privacy-safe SW silently.
initPWA();
registerServiceWorker();

// Phase 5A: /s/{token} renders the branded public share page with ZERO
// login redirect — everything else boots the normal authenticated App.
const path = window.location.pathname;
const publicShareToken = path.startsWith("/s/") ? decodeURIComponent(path.slice(3)) : null;

ReactDOM.createRoot(document.getElementById("root")!).render(
  <React.StrictMode>
    <ErrorBoundary>
      {publicShareToken ? <PublicSharePage token={publicShareToken} /> : <App />}
    </ErrorBoundary>
  </React.StrictMode>
);
