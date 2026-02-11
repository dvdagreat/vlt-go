# Quick Reference - vlt-go

## ✅ Installation Complete!

The `vlt_go` and `vlt_daemon_go` commands are now available globally from any directory.

### Installation Location
```
C:\Users\dvdagreat\go\bin\vlt_go.exe
C:\Users\dvdagreat\go\bin\vlt_daemon_go.exe
```

### Verify Installation
```bash
# From any directory:
vlt_go --help
vlt_daemon_go
```

## Quick Start Guide

### 1. Add Your First Credential
```bash
vlt_go pass add
# Follow the prompts to enter:
# - Service (e.g., github)
# - Identifier (e.g., your username)
# - Secret (your password)
# - Master password (create one - this encrypts everything)
```

### 2. Retrieve a Credential
```bash
vlt_go pass get
# Select service and identifier from interactive menu
# Password will be copied to clipboard (auto-clears after 30 seconds)
```

### 3. Use the Daemon (Optional)
To avoid typing your master password repeatedly:

```bash
# Terminal 1: Start the daemon
vlt_daemon_go

# Terminal 2: Use vlt_go normally
vlt_go pass get
# Password will be cached for 5 minutes!
```

## Common Commands

### Password Management
```bash
vlt_go pass add                      # Add new credential (interactive)
vlt_go pass add -S github -I user    # Add with flags
vlt_go pass get                      # Get credential (interactive)
vlt_go pass get -S github -I user    # Get with flags
vlt_go pass edit -S github -I user   # Edit existing credential
vlt_go pass rm -S github -I user     # Remove credential
```

### Configuration
```bash
vlt_go cfg reset-pass    # Change master password
vlt_go cfg purge         # Delete entire vault (careful!)
```

### Help
```bash
vlt_go --help            # General help
vlt_go pass --help       # Password commands help
vlt_go cfg --help        # Config commands help
```

## File Locations

### Vault Database
```
%USERPROFILE%\.vlt\vault.db
(C:\Users\dvdagreat\.vlt\vault.db)
```

### Encryption Salt
```
%USERPROFILE%\.vlt\salt
(C:\Users\dvdagreat\.vlt\salt)
```

### Daemon Socket (Windows)
```
\\.\pipe\vlt_cred_manager
```

## Security Notes

⚠️ **Important:**
- Master password is NEVER stored anywhere
- If you forget it, there's NO recovery (by design)
- All credentials are encrypted with AES-256-GCM
- Vault is 100% local - never touches the internet

✅ **Best Practices:**
- Use a strong, memorable master password
- Consider backing up `~/.vlt/` directory to encrypted storage
- Use the daemon only on trusted machines
- Close daemon when not in use for extended periods

## Troubleshooting

### Command not found
```bash
# Check if GOPATH/bin is in PATH
echo $env:PATH

# If not, add to PATH:
# C:\Users\dvdagreat\go\bin should be in your PATH
```

### Database locked
```bash
# Another vlt_go process might be running
# Close it and try again
```

### Daemon connection failed
```bash
# Start the daemon first:
vlt_daemon_go

# Then use vlt_go in another terminal
```

## Examples

### GitHub Credentials
```bash
vlt_go pass add -S github -I myusername
# Enter password when prompted
# Enter master password

vlt_go pass get -S github -I myusername
# Password copied to clipboard!
```

### AWS Keys
```bash
vlt_go pass add -S aws -I access_key
vlt_go pass add -S aws -I secret_key
```

### SSH Passphrases
```bash
vlt_go pass add -S ssh -I id_rsa_passphrase
```

## Uninstall

To remove the binaries:
```bash
del C:\Users\dvdagreat\go\bin\vlt_go.exe
del C:\Users\dvdagreat\go\bin\vlt_daemon_go.exe
```

To remove all data:
```bash
vlt_go cfg purge
# Or manually:
rmdir /s C:\Users\dvdagreat\.vlt
```
