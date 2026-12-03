# Delve Debugging Guide

### 1. Install Delve
```bash
go install github.com/go-delve/delve/cmd/dlv@latest
```

### 2. Debug Application Main Execution
```bash
dlv debug main.go
```

### 3. Debug Unit Tests
```bash
dlv test ./...
```

### 4. Useful Delve Debug Commands
- `b main.go:250` : Set breakpoint at line 250
- `c` : Continue execution
- `n` : Next line
- `s` : Step into function
- `p variableName` : Print variable contents
- `goroutines` : Inspect active worker goroutines
