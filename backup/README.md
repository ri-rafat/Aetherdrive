# backup/ — Lightweight Backup Policy

AetherDrive keeps backups deliberately small and fast, matching the low-resource target.

## Policy

1. **Database + config (mandatory, lightweight)**
   `backup/scripts/snapshot_db.sh` performs a safe **SQLite online backup**
   (`VACUUM INTO` — consistent, non-blocking, WAL-aware), gzips it into
   `backup/snapshots/`, and auto-deletes snapshots older than **7 days**.
   It **never** duplicates `data/storage/` (user blobs).

2. **User files (optional, incremental)**
   Blob storage under `data/storage/` is backed up separately with incremental rsync,
   e.g. run from cron on a schedule you choose:

   ```sh
   rsync -a --delete data/storage/ user@nas:/backups/aetherdrive/storage/
   ```

   This keeps DB snapshots tiny (KB–MB) while user data gets proper incremental handling.

## Restoring

```sh
gunzip -c backup/snapshots/aether-YYYYmmdd-HHMMSS.db.gz > data/aether.db
# then restart the server; WAL/SHM files will be rebuilt automatically
```

## Encryption key backup (CRITICAL — Phase 4C)

AetherDrive encrypts every file at rest with AES-256-GCM (64 KB chunks,
per-file envelope DEKs) using one master KEK:

- **Key file:** `data/.master.key` (auto-generated on first boot, mode `0600`).
- **Or environment variable:** `AETHER_MASTER_KEY` (64-char hex, 32 bytes).

**Back up the master key separately from `data/storage/`.** Never store the
key next to the encrypted blobs or inside the same rsync target, and never
commit it to git. Store it in a password manager, sealed backup, or secret
manager with restricted access.

If the master key is lost, every encrypted file becomes permanently
unrecoverable — the DEKs are wrapped with it and cannot be rebuilt. A database
snapshot alone is **not** a complete backup: restore needs both `aether.db`
and the matching master key. If you rotate or replace the key, old files can
no longer be decrypted.

Example (separate, restricted backup):

```sh
install -m 600 data/.master.key /secure-offline-backup/aetherdrive-master.key
```

## Cadence recommendation

- DB snapshot: hourly to daily (cheap).
- rsync of storage: daily or on your desired RPO.
