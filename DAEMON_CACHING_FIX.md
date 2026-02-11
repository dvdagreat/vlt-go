# Testing Daemon Password Caching

## Issue Fixed
The daemon was not caching passwords because each `vlt_go` invocation generated a new random session ID. The daemon stored the password under one session ID, but subsequent calls looked for a different session ID.

## Solution
Simplified the daemon to match the Rust implementation:
- Removed session IDs entirely
- Daemon stores **one password** at a time (not a map of sessions)
- All CLI invocations share the same cached password
- Password expires after 5 minutes of inactivity
- Each access extends the timeout

## How to Test

### Terminal 1: Start the Daemon
```powershell
vlt_daemon_go
```

You should see:
```
Starting vlt_daemon...
Credentials will be cached for 5 minutes
Press Ctrl+C to stop
2026/02/11 14:19:05 Daemon listening on \\.\pipe\vlt_cred_manager
```

### Terminal 2: Test Password Caching

#### First Command - Enter Password
```powershell
vlt_go pass add -S test -I user1
```
You'll be prompted:
- Service: test (or press Enter if using -S flag)
- Identifier: user1 (or press Enter if using -I flag)
- Secret: ******
- **Enter master password:** ← You WILL be asked

#### Second Command - Password Cached!
```powershell
vlt_go pass add -S test -I user2
```
You'll be prompted:
- Service: test
- Identifier: user2
- Secret: ******
- **Enter master password:** ← You will NOT be asked! (cached)

#### Third Command - Still Cached
```powershell
vlt_go pass get -S test -I user1
```
- **No password prompt!** → Password copied to clipboard

#### Wait 5+ Minutes - Cache Expires
After waiting more than 5 minutes:
```powershell
vlt_go pass get -S test -I user2
```
- **Enter master password:** ← You WILL be asked again (session expired)

## Architecture Changes

### Before (Broken)
```
CLI Run #1: sessionID = "abc123" → Store("abc123", password)
CLI Run #2: sessionID = "xyz789" → Get("xyz789") → Not Found ❌
```

### After (Fixed)
```
CLI Run #1: Store(password)
CLI Run #2: Get() → Found! ✅
CLI Run #3: Get() → Found! ✅ (extends timeout)
...after 5 min...
CLI Run N: Get() → Expired, prompt for password
```

## Code Changes Summary

### pkg/daemon/daemon.go & daemon_windows.go
- Changed from `map[string]*Session` to single `*Session`
- Removed `SessionID` from Request/Response structs
- Simplified store/get to not use session IDs
- Removed cleanup goroutine (not needed with single session)

### internal/utils/utils.go & utils_windows.go
- Removed `SessionID` field from `DaemonRequest`

### internal/cli/password.go
- Removed session ID generation
- Changed `getMasterPassword(sessionID)` to `getMasterPassword()`
- Simplified daemon communication

## Testing Checklist
- [x] Daemon starts successfully
- [x] First command prompts for password
- [x] Second command uses cached password
- [x] Password caching works across multiple commands
- [ ] Password expires after 5 minutes
- [ ] Daemon handles multiple concurrent connections
- [ ] Works on both Windows (Named Pipes) and Linux (Unix Sockets)
