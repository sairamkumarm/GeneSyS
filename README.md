# GeneSyS

## Introduction

GeneSyS is a lightweight, deterministic, and content-driven file synchronization system. It uses a single binary to act as both client and server, allowing any directory to become a sync-enabled repository. Syncing is metadata-first, fully two-way per command, and relies on QUIC as a high-performance transport layer.

---

## Features and Benefits

* **Single Binary, Multiple Roles**: Acts as both client and server; no separate daemon required.
* **Content-Addressed Syncing**: File identity determined by path and hash; guarantees accuracy.
* **Unidirectional Per Command**: `push` and `pull` are independent, avoiding merge conflicts.
* **Explicit Deletion Handling**: Tombstones preserve deletion intent; can be cleared on demand.
* **QUIC Transport**: Fast, parallelized file transfers with dedicated streams.
* **Multiple Remotes Supported**: Add, list, and delete multiple remote endpoints.
* **Deterministic and Replay-Safe**: All operations are predictable and idempotent.
* **Future-Ready**: Plans for remote metadata caching and multi-remote automated pushes.

---

## Commands

* `genesys init <folder>`: Initialize a folder as a GeneSyS repo.
* `genesys serve --port <n>`: Start the server to expose QUIC endpoints.
* `genesys remote add <name> <quic://ip:port>`: Add a remote.
* `genesys remote list`: List all configured remotes.
* `genesys remote delete <name>`: Remove a remote.
* `genesys pull <remote>`: Pull changes from a remote to local.
* `genesys push <remote>`: Push local changes to a remote.
* `genesys clean`: Optional; clears tombstones after explicit intent.

---

## Use Cases

1. **Personal Multi-Device Sync**: Keep files in sync between multiple computers or laptops without cloud reliance.
2. **Government/Enterprise Secure Sync**: Metadata-first and explicit deletion handling makes it suitable for sensitive environments.
3. **Edge Devices and Low-Powered Systems**: Server-only mode allows lightweight devices to participate without initiating sync.
4. **Incremental Backup**: Push-only or pull-only workflows allow incremental backups without destructive merges.
5. **Auditable File State**: Git-style deterministic state and tombstones provide a clear history of changes and deletions.

