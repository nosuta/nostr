# Fork maintenance

This repository is a client-only fork of `go-nostr`. It is published as
`github.com/nosuta/nostr` and consumed by `concord-go` (root, `av`, and
`gui/go` modules). The fork intentionally diverges from upstream in a few
places; this document records what those divergences are and how to re-apply
them after cherry-picking upstream changes.

## Intentional divergences

| Area | Change | Why |
| --- | --- | --- |
| Module path | `fiatjaf.com/nostr` / `github.com/nbd-wtf/go-nostr` -> `github.com/nosuta/nostr` | All imports in this fork and its consumers use the new path. |
| Relay/server code | Removed `khatru`, `eventstore`, `schema`, `sdk`, `nip86` | Client-only library; less code to compile. |
| Relay pool | `nostrx` (AUTH dedup, cooldowns, warm-up, batched fetch) folded into the core `nostr` package | Single frontend entry point; no separate wrapper module. |
| Blossom | I/O-free types/BUD-11 helpers only; fasthttp client removed | fasthttp does not support js/wasm. |
| Web/Wasm | Standard Go `js/wasm` only; the `tinygo` build variants were removed | TinyGo support was removed from godash, so the fork targets the standard Go toolchain for both native and Web. |
| Relay transport | `relay_js.go` (`//go:build js`) for browser WebSockets | `relay.go` is `//go:build !js`. |

Concord-side code that used to live in `pkg/nostrx` and `pkg/blossom` now lives
here. Do not reintroduce those packages in `concord-go`.

## Build-tag map

| Tag | Files | Purpose |
| --- | --- | --- |
| `js` | `relay_js.go`, `relay_js_test.go`, `testnet_js_test.go` | Browser WebSocket transport and wasm test skips. |
| `!js` | `relay.go`, `relay_test.go`, `testnet_native_test.go` | Native network transport and local-relay tests. |
| `libsecp256k1` | `signature_libsecp256k1.go` | Optional native CGo signing backend; never enabled on Web. |

When adding a new feature, check whether the native and Go js/wasm builds still
compile. Prefer a new build-tagged `js` file over editing an untagged upstream
file: it keeps upstream merges small. The `tinygo` and `!tinygo` tags no longer
exist.

## Upstream baseline and review

A full merge is not the goal: most of the diff from upstream is intentional
(see above), so merging would just re-create the same conflicts every time.
`UPSTREAM_BASE` records the last upstream commit whose client-side changes have
been reviewed. The `gitnostr.com` HTTPS mirror tracks upstream (`2cec1c9` was
its head when the baseline was recorded); the `nostr://` remote named
`upstream` is stale, and the canonical source is
`https://github.com/nbd-wtf/go-nostr.git`.

Review newer upstream work with:

```sh
scripts/check-upstream.sh --fetch   # or set UPSTREAM_REMOTE / UPSTREAM_REF
```

It lists only commits touching client-side paths (the server-side packages
removed on purpose are excluded) plus a diffstat. Cherry-pick only what this
fork needs; do not merge the whole tree. When the review is done, update
`UPSTREAM_BASE` to the new upstream head.

## Applying an upstream change

1. Work in a topic branch and cherry-pick the relevant upstream commit(s).
   Conflict resolution should keep the intentional divergences above; take
   upstream code for genuinely shared logic.
2. Re-run the import rewrite: every Go import of `fiatjaf.com/nostr` or
   `github.com/nbd-wtf/go-nostr` must become `github.com/nosuta/nostr`.
   `git grep -n 'fiatjaf.com/nostr\|github.com/nbd-wtf/go-nostr' -- '*.go'`
   must be empty. Upstream also rewrites its own imports, so repeat this after
   every cherry-pick.
3. Verify (all four must pass):

   ```sh
   gofmt -l .                         # must print nothing
   go build ./... && go vet ./...
   go test ./...
   # Go js/wasm, using wasmbrowsertest as go_js_wasm_exec + Chrome:
   GOOS=js GOARCH=wasm go test -short ./...
   ```

   A locally installed `go_js_wasm_exec` compiled against an older Go may look
   for a stale `GOROOT`; set `GOROOT=$(go env GOROOT)` when running the Go
   js/wasm command in that case.
4. Tag the result (`git tag -a vX.Y.Z -m ...`), push the commit and tag to
   `origin`, then bump the dependency in all three `concord-go` modules with
   `go get github.com/nosuta/nostr@vX.Y.Z`. `go.work.sum` usually needs no
   change: the module-level `go.sum` files already carry the hashes.

## Upstream review log

Commits cherry-picked since the original baseline `2cec1c9` (2026-11-21):

| Upstream | Fork commit | Notes |
| --- | --- | --- |
| `72a5be5` | `e92fc98` | Fix `AppendUnique` skipping only one duplicate. |
| `03a55cc` | `04b8229` | Only encode `identifier` when present/addressable. |
| `5fe6a74` | `710614c` | Strict negentropy hex decoding. |
| `28e324b` | `5edf476` | `EntityPointer.AsFilter` only adds a `d` tag for addressable kinds; the `sdk` hunk was dropped (package removed). |
| `cbe9f60` | `64c92ed` | Drain stored events before forwarding CLOSED; the upstream test was adapted to the fork's EOSE API. |
| `2efc33a` | `46deac3` | `NEG-ERR` label; the fork's `bytes.Buffer` encoder is still used for this envelope. |
| `a9d6abb` | `218f55f` | NIP-67 EOSE hints: `EndOfStoredEvent.Hint` and `dispatchEose(hint)`. |
| `545360d` | `983b5ca` | `EOSEEnvelope.SubscriptionID` used for relay lookup. |
| `9669b4b` | `2b10491` | `EOSEEnvelope` struct + multi-filter REQ encoding; `khatru` hunk dropped. |

The struct form lives in `envelopes.go` and the hint parsing in `relay_js.go`,
so native and Go wasm encode the same wire format. The follow-up commit adapts
the fork's test to `EndOfStoredEvent`.

`UPSTREAM_BASE` is now `26892fc`. Most of the remaining upstream commits
touching client paths were reviewed at title level and intentionally not
applied: blossom/fasthttp client code, `sdk`/`nip86`/`khatru` (removed
packages), pool and penalty-box rework (replaced by the folded pool), and NIPs
Concord does not use. Taking them would fight the intentional divergences
rather than improve concord-go.

After TinyGo removal, the client-side backlog was reviewed again and the safe,
Web-compatible fixes were taken: negentropy varint encoding plus decode guards
and `Abort()`, NIP-77 filter enforcement and context cancellation, the NIP-61
nil DLEQ guard, NIP-27 trailing-slash URL parsing, NIP-54 identifier
normalization, unknown-field tolerance when decoding events, the NIP-46 handler
tag length guard, and the NIP-46 RPC liveness channels. The NIP-46
`nip04_*` -> `nip44_*` error-label fix comes from the canonical GitHub branch
(`57683d4`), which is not part of the gitnostr history.

## Web/wasm runtime constraints

- A `syscall/js` call that throws panics the Go program, so browser APIs must
  be called only with valid arguments. `relay_js.go` clamps close codes to
  1000/3000-4999 and truncates close reasons to 123 bytes for this reason.
- `coder/websocket` itself calls `WebSocket.close(1011, ...)` from inside its
  JavaScript error listener and waits there for the close event. The
  `WebSocket.prototype.close` wrapper in godash's `worker.js` template must stay:
  it both avoids the invalid-code exception and delivers a synthetic close
  event so the Go side cannot deadlock. The nostr-side clamp removes our own
  1006 call sites but cannot remove that dependency-side path.
- Live network tests are skipped in `-short` mode (`nip11.TestFetch`). Local
  relay tests are skipped under `//go:build js`; browsers cannot provide the
  raw loopback WebSocket listeners they need.
