# TODO / Known Issues

## Interactive Mode Issues

### 1. `exit` command doesn't return to shell properly
- User types `exit` in interactive menu (`e.cat>`)
- Expected: return to attached shell session
- Actual: exits entire program / drops connection
- Need to check `InteractivePrompt` exit handling in `pty.go`

### 2. Verify Ctrl+] detach works correctly
- Should detach client only, keep remote shell alive
- Need to test: connect → Ctrl+] → reconnect → same shell

### 3. Ctrl+O interactive key
- Currently set to 0x0f (Ctrl+O)
- Verify it opens menu correctly
- Verify Tab/autocomplete still works in shell

### 4. `--up` auto-update
- TLS handshake timeout on download
- Fix: increased timeout to 120s, added 3 retries with backoff
- Need to verify after rebuild

### 5. Progress bar shows "B)" at end
- `inject: 100% (9.8MB/9.8MB)B)`
- Extra "B)" suffix in `PrintProgress` output

### 6. Bootstrap script spam on connect
- Shows full python/ruby/perl fallback chain every connect
- Should only show on first connect or be quieter

## Build/Release
- [ ] Rebuild with update fixes and test `--up`
- [ ] Verify all cross-platform builds (darwin arm64/amd64, linux all arches)
- [ ] Tag release v0.1.25