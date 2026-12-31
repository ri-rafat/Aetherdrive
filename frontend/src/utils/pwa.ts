// Phase 11C: PWA install prompt capture + silent service-worker
// registration. Zero server load; install UI appears ONLY when the browser
// signals installability via beforeinstallprompt.
import { useEffect, useState } from "react";

interface BeforeInstallPromptEvent extends Event {
  prompt: () => Promise<void>;
  userChoice: Promise<{ outcome: "accepted" | "dismissed" }>;
}

let deferredPrompt: BeforeInstallPromptEvent | null = null;
const listeners = new Set<() => void>();

function notify() {
  listeners.forEach((l) => l());
}

/** Call once at boot: captures beforeinstallprompt for the optional menu item. */
export function initPWA(): void {
  if (typeof window === "undefined") return;
  window.addEventListener("beforeinstallprompt", (e) => {
    e.preventDefault();
    deferredPrompt = e as BeforeInstallPromptEvent;
    notify();
  });
  window.addEventListener("appinstalled", () => {
    deferredPrompt = null;
    notify();
  });
}

/** Show the native install prompt (returns true when the user accepts). */
export async function promptInstall(): Promise<boolean> {
  if (!deferredPrompt) return false;
  const evt = deferredPrompt;
  deferredPrompt = null;
  try {
    await evt.prompt();
    const choice = await evt.userChoice.catch(() => ({ outcome: "dismissed" as const }));
    return choice.outcome === "accepted";
  } catch {
    return false;
  } finally {
    notify();
  }
}

/** React hook: { canInstall, install } — canInstall is false unless offered. */
export function useInstallPrompt(): { canInstall: boolean; install: () => Promise<boolean> } {
  const [canInstall, setCanInstall] = useState<boolean>(() => !!deferredPrompt);
  useEffect(() => {
    const listener = () => setCanInstall(!!deferredPrompt);
    listeners.add(listener);
    listener();
    return () => {
      listeners.delete(listener);
    };
  }, []);
  return { canInstall, install: promptInstall };
}

/** Register /sw.js silently when supported and in a secure context. */
export function registerServiceWorker(): void {
  if (typeof navigator === "undefined" || !("serviceWorker" in navigator)) return;
  if (typeof window === "undefined" || !window.isSecureContext) return;
  // Headless automation profiles have no persistent storage — the optional
  // app-shell cache is skipped there; real browsers register normally.
  if (navigator.webdriver) return;
  window.addEventListener("load", () => {
    navigator.serviceWorker.register("/sw.js").catch(() => {
      /* service worker is an optional enhancement */
    });
  });
}
