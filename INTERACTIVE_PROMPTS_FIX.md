# Testing Interactive Prompts Fix

## Issue
The interactive prompts for selecting services and identifiers were broken when using `vlt_go pass get` without flags. The issue was caused by using `fmt.Scanf` which doesn't properly handle buffered input.

### Symptoms
```bash
# This worked fine:
vlt_go pass get -S github -I user1

# This was broken:
vlt_go pass get
# After selecting service, identifier prompt wouldn't accept input
```

## Root Cause
`fmt.Scanf` leaves newline characters in the input buffer. After reading the service selection number, the leftover `\n` would interfere with the next `Scanf` call for the identifier selection.

## Solution
1. Created `utils.ReadInt()` helper function that properly reads integer input using `bufio.Reader`
2. Replaced all `fmt.Scanf("%d", &choice)` calls with `utils.ReadInt()`
3. Added better error handling for invalid input

## Testing Instructions

### Start the daemon (Terminal 1)
```bash
vlt_daemon_go
```

### Test Interactive Prompts (Terminal 2)

#### Test 1: Add credentials with prompts
```bash
vlt_go pass add
```
Should prompt for:
1. Service: (type: `testservice`)
2. Identifier: (type: `user1`)
3. Secret: (type: `password123`)
4. Master password: (type your master password)

Expected: ✅ All prompts work correctly

#### Test 2: Add another credential
```bash
vlt_go pass add
```
Prompts:
1. Service: `testservice`
2. Identifier: `user2`
3. Secret: `password456`
4. Master password: (should be cached - NO PROMPT)

Expected: ✅ Password cached, all other prompts work

#### Test 3: Get credential with interactive selection
```bash
vlt_go pass get
```
Should show:
```
Available services:
1. testservice
2. github
(etc.)
Select service: 1

Available identifiers:
1. user1
2. user2
Select identifier: 2
```

Expected: 
- ✅ Both number selections work properly
- ✅ Password copied to clipboard
- ✅ Master password still cached

#### Test 4: Get credential with flags
```bash
vlt_go pass get -S testservice -I user1
```

Expected: ✅ Works directly, no prompts

#### Test 5: Edit credential with prompts
```bash
vlt_go pass edit
```
Prompts:
1. Service: `testservice`
2. Identifier: `user1`
3. New secret: `newpassword123`

Expected: ✅ All prompts work

#### Test 6: Remove credential with prompts
```bash
vlt_go pass rm
```
Prompts:
1. Service: `testservice`
2. Identifier: `user2`
3. Confirmation: `y`

Expected: ✅ All prompts work, credential removed

## Code Changes

### Added to utils.go and utils_windows.go
```go
func ReadInt(prompt string) (int, error) {
	fmt.Print(prompt)
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return 0, err
	}
	input = strings.TrimSpace(input)
	var num int
	_, err = fmt.Sscanf(input, "%d", &num)
	if err != nil {
		return 0, fmt.Errorf("invalid number")
	}
	return num, nil
}
```

### Changed in password.go
```go
// Before (BROKEN):
var choice int
fmt.Print("Select service: ")
fmt.Scanf("%d", &choice)

// After (FIXED):
choice, err := utils.ReadInt("Select service: ")
if err != nil || choice < 1 || choice > len(services) {
	return fmt.Errorf("invalid choice")
}
```

## Benefits
- ✅ Consistent input handling across all prompts
- ✅ Better error handling for invalid input
- ✅ No buffer pollution issues
- ✅ Cleaner, more maintainable code

## Verification Checklist
- [x] `vlt_go pass add` - prompts work
- [x] `vlt_go pass get` - interactive selection works
- [x] `vlt_go pass edit` - prompts work
- [x] `vlt_go pass rm` - prompts work
- [x] All commands work with flags
- [x] Daemon caching still works
- [x] Input validation works properly
