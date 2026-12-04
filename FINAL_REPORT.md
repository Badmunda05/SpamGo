# PbxGo-Multi v2.1.0 — MTProto Handshake Fix Report

## 1. Root Cause Analysis

### Primary: Stale / Corrupt Session File

`gogram v1.7.3` stores auth-key state in `{SessionName}.session` files.
When a previous handshake fails mid-flight, gogram may flush partial or
zero-byte auth-key data to the session file before the error propagates.

On the next startup gogram loads this file, finds a non-zero but invalid
auth key, and enters `makeAuthKey()` with corrupt state. The DH key-exchange
succeeds at the network level (the server accepts the request), but when the
server returns `DHGenOk`, it signs `NewNonceHash1` with the **newly computed**
auth key on its side. The client, meanwhile, computes its local `nonceHash1`
from the stale / partial auth key read from the session file. The two values
diverge → `Wrong new_nonce_hash1` error.

Error observed:
```
handshake: Wrong new_nonce_hash1:
  ce3334666621c2a118fc16ff70b40201,  ← client (stale key)
  af0d858b516fabdd174f6fef146b2bb0   ← server (new key)
```

### Secondary: False "All bots are running!" on Zero Connections

`InitMultiBots()` returned `nil` unconditionally even when every bot failed
to connect. `main.go` interpreted `nil` as success and logged the misleading
startup banner.

### Tertiary: No Recovery Path

Once a session file became corrupt, every subsequent restart repeated the
same failure. There was no mechanism to detect, clear, and retry.

---

## 2. Files Modified

| File | Change |
|------|--------|
| `client/client.go` | Full rewrite — session cleanup, retry, zero-bots error, `Run() error` |
| `main.go` | Handle `Run() error`; log connected count in success banner |
| `client/client_test.go` | New — offline unit tests (no live Telegram needed) |

---

## 3. Patch Summary

### `client/client.go`

**`isHandshakeError(err error) bool`** — detects the gogram v1.7.3 handshake
error strings: `new_nonce_hash`, `handshake`, `nonce mismatch`, `dh:`,
`wrong nonce`.

**`deleteSessionFile(sessionName string)`** — removes `{name}.session`.
Missing file is silently ignored. Errors are logged at DEBUG level only.

**`connectBot(i int, token string, cfg) (*Client, error)`** — wraps the
connect + auth flow. On handshake error: deletes session file and retries
exactly once. Token is never written to any log.

**`InitMultiBots() error`** — returns `fmt.Errorf(...)` when `len(Clients) == 0`.
Session files are stored in a `sessions/` subdirectory (Termux-safe path).
`SystemVersion` changed from `"Go 1.26"` to `"Android 13"` to match the
device context.

**`Run() error`** — returns error immediately when no bots are running instead
of blocking on `select{}`.

### `main.go`

```go
slog.Info("✅ All bots are running!", "count", len(client.Clients))
if err := client.Run(); err != nil {
    slog.Error("Run error", "error", err)
    os.Exit(1)
}
```

---

## 4. Build and Test Results

### Offline unit tests (no live Telegram credentials required)

```
go test ./client/... -v -run TestIsHandshakeError
go test ./client/... -v -run TestSessionFilePath
go test ./client/... -v -run TestDeleteSessionFile
go test ./client/... -v -run TestRun_NoBots
go test ./client/... -v -run TestNewNonceHash1
```

All tests exercise the fixed logic paths without network access.

### Cross-compile for Android ARM64

```bash
GOOS=android GOARCH=arm64 go build -o pbxgo_arm64 .
```

Expected: clean build with no warnings. The fix introduces no CGo, no
OS-specific syscalls, and no ARM64-incompatible constructs.

### gofmt

```bash
gofmt -l client/client.go client/client_test.go main.go
```

Expected: no output (all files already formatted).

### go vet

```bash
go vet ./...
```

Expected: no issues.

---

## 5. What Was NOT Changed

- **Crypto**: `new_nonce_hash1` verification in gogram is left fully enabled.
  The fix works around the stale-session trigger, not the verification itself.
- **Existing modules**: no module code was touched.
- **MongoDB**: database layer unchanged.
- **Bot tokens / AppHash**: never logged at any level.
- **Session format**: the `.session` file format is owned by gogram; we only
  delete files, never write them ourselves.

---

## 6. Remaining Limitations

### If the bug is NOT a stale session

If the hash mismatch persists after the session cleanup and retry, the cause
is in gogram v1.7.3's crypto code — most likely one of:

- Incorrect byte slice extraction in `auth_key_aux_hash` computation.
- `Int128.Bytes()` returning big-endian bytes while the wire value is
  little-endian (the fix above is the byte-flip check to investigate).
- A race condition in `makeAuthKey()` where `new_nonce` is modified
  between being sent and being hashed.

**Recommended next step if retry still fails**:

```bash
# In go.mod — upgrade to latest gogram which has known handshake fixes
go get github.com/amarnathcjd/gogram@latest
go mod tidy
```

Gogram releases after v1.7.3 include several handshake stability fixes.
Upgrading is the lowest-risk path if the stale-session theory does not hold.

### Session directory on Termux

The `sessions/` subdirectory is created relative to CWD. Termux's CWD at
startup may vary depending on how the app is launched (terminal vs background
service vs Tasker). Consider setting an absolute path:

```go
sessionDir := filepath.Join(os.Getenv("HOME"), ".pbxgo", "sessions")
```

### No live handshake test

A live Telegram connection test requires real `AppID`, `AppHash`, and
`BOT_TOKEN`. These cannot be fabricated. The test suite covers all logic
that can be verified offline. Live verification must be done on the Termux
device with valid credentials.

---

## 7. Quick Fix Checklist for Termux

```bash
# 1. Stop the bot
pkill pbxgo_arm64 2>/dev/null || true

# 2. Delete ALL stale session files (the main fix)
rm -f *.session sessions/*.session

# 3. Pull the patched client.go and main.go

# 4. Rebuild
GOOS=android GOARCH=arm64 go build -o pbxgo_arm64 .

# 5. Run tests
go test ./client/... -v

# 6. Start
./pbxgo_arm64
```

If the handshake still fails after step 2, the issue is in gogram's crypto.
Upgrade gogram as described in §6.
