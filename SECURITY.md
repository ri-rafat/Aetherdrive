# Security Policy

## Reporting a vulnerability

Please report security issues privately by email to the maintainer:

**rafatk302@gmail.com**

Please include:

- A description of the issue and its impact
- Steps to reproduce (proof-of-concept, request/response traces)
- Affected version / commit, and your deployment shape (binary / Docker)

Do **not** open a public GitHub issue for an undisclosed vulnerability, and do
not commit secrets, master keys (`data/.master.key` / `AETHER_MASTER_KEY`),
databases, or user data to the repository.

## Response expectations

We aim to acknowledge reports within a few days, verify the issue, and ship a
fix through a tagged release. Fixes are published in GitHub Releases with
updated `SHA256SUMS.txt` checksums; update with the one-command updater:

```bash
curl -fsSL https://raw.githubusercontent.com/ri-rafat/Aetherdrive/main/deploy/install.sh | sudo bash -s -- --update
```

## Operator hardening reminders

- Run with `DEV_MODE=false` in production and create the first admin through
  the first-run setup flow.
- Back up `data/.master.key` (or your `AETHER_MASTER_KEY`) separately from
  `data/storage/` — losing it makes encrypted files unrecoverable.
- Put Caddy/Nginx/Traefik in front for HTTPS (templates in `deploy/`).
