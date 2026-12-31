// Central product & credits metadata for the About AetherDrive page.
// All maintainer / project links live in this one object — edit here, nowhere else.
export const ABOUT_INFO = {
  productName: "AetherDrive",
  tagline: "Ultra-lightweight, high-concurrency self-hosted cloud storage",
  version: "1.1.0",
  license: "MIT License",

  // ── Maintainer / developer credits ─────────────────────────────────────
  creator: "Rafat",
  organization: "Plusweb solution ltd",
  role: "Creator & Lead Maintainer",
  website: "https://github.com/ri-rafat",
  repoUrl: "https://github.com/ri-rafat/aetherdrive",
  supportEmail: "rafatk302@gmail.com",

  // ── One-command Linux installer / updater ──────────────────────────────
  installCommand:
    "curl -fsSL https://raw.githubusercontent.com/ri-rafat/aetherdrive/main/deploy/install.sh | sudo bash",
  updateCommand:
    "curl -fsSL https://raw.githubusercontent.com/ri-rafat/aetherdrive/main/deploy/install.sh | sudo bash -s -- --update",
  dockerUpdateCommand: "docker compose pull && docker compose up -d",
};

export type AboutInfo = typeof ABOUT_INFO;
