# Interactive Selection for Edit and Remove Commands

## Enhancement
Added interactive service and identifier selection to `vlt_go pass edit` and `vlt_go pass rm` commands, matching the UX of `vlt_go pass get`.

## Before

### Edit Command
```bash
vlt_go pass edit
Service: github        # Had to type exact name
Identifier: user1      # Had to type exact identifier
New secret: ******
```

### Remove Command
```bash
vlt_go pass rm
Service: github        # Had to type exact name
Identifier: user1      # Had to type exact identifier
Remove credential for github/user1? (y/n): y
```

**Problems:**
- ❌ Had to remember exact service names
- ❌ Had to remember exact identifier names
- ❌ Risk of typos leading to "not found" errors
- ❌ No visibility into what credentials exist

## After

### Edit Command
```bash
vlt_go pass edit

Available services:
1. github
2. aws
3. gitlab
Select service: 1

Available identifiers:
1. personal
2. work
3. backup
Select identifier: 2

New secret: ******
# ✅ Credential updated successfully
```

### Remove Command
```bash
vlt_go pass rm

Available services:
1. github
2. aws
3. gitlab
Select service: 1

Available identifiers:
1. personal
2. work
3. backup
Select identifier: 3

Remove credential for github/backup? (y/n): y
# ✅ Credential removed successfully
```

## Implementation Details

### Service Selection
Both commands now show:
- List of all services with credentials
- Numbered selection menu
- Error if no credentials exist

### Identifier Selection
After selecting service:
- List of all identifiers for that service
- Numbered selection menu
- Error if no identifiers for selected service

### No "Create New" Option
Unlike `pass add`, these commands only show existing credentials:
- You can only edit/remove what exists
- No option to create new service
- No text input fallback

### Flags Still Work
Direct operation with flags (no prompts):
```bash
vlt_go pass edit -S github -I work
vlt_go pass rm -S github -I backup
```

## Code Changes

### HandlePasswordEdit
```go
func HandlePasswordEdit(service, identifier string) error {
    // ... setup store ...
    
    // If service/identifier not provided via flags
    if service == "" || identifier == "" {
        // Show service selection
        services, _ := store.GetServiceList()
        fmt.Println("\nAvailable services:")
        for i, s := range services {
            fmt.Printf("%d. %s\n", i+1, s)
        }
        choice, _ := utils.ReadInt("Select service: ")
        service = services[choice-1]
        
        // Show identifier selection for chosen service
        identifiers, _ := store.GetIdentifierListByServiceName(service)
        fmt.Println("\nAvailable identifiers:")
        for i, id := range identifiers {
            fmt.Printf("%d. %s\n", i+1, id)
        }
        choice, _ = utils.ReadInt("Select identifier: ")
        identifier = identifiers[choice-1]
    }
    
    // Prompt for new secret
    newSecret, _ := utils.ReadPassword("New secret: ")
    
    // ... update credential ...
}
```

### HandlePasswordRemove
Same selection logic as `HandlePasswordEdit`, followed by confirmation prompt.

## Consistency Across Commands

All password commands now have consistent UX:

| Command | Service Selection | Identifier Selection | Extra Options |
|---------|------------------|---------------------|---------------|
| `pass add` | ✅ List + "Create new" | ❌ Text input | Create new service |
| `pass get` | ✅ List only | ✅ List only | - |
| `pass edit` | ✅ List only | ✅ List only | - |
| `pass rm` | ✅ List only | ✅ List only | Confirmation prompt |

**Logic:**
- `add`: Can create new service (adding new credentials)
- `get/edit/rm`: Only existing credentials (operating on existing data)

## User Experience Benefits

### ✅ Discoverability
- See all your services at a glance
- See all identifiers for a service
- Easy to browse what you have stored

### ✅ Error Prevention
- No typos in service/identifier names
- Can't accidentally edit/remove wrong credential
- Clear confirmation before deletion

### ✅ Speed
- Faster than typing exact names
- Number selection is quick
- No need to remember exact names

### ✅ Consistency
- Same UX across all commands
- Predictable behavior
- Easy to learn and use

## Testing Scenarios

### Test 1: Edit with Selection
```bash
vlt_go pass edit

Available services:
1. github
Select service: 1

Available identifiers:
1. personal
2. work
Select identifier: 1

New secret: ******
✅ Credential updated successfully
```

### Test 2: Remove with Selection
```bash
vlt_go pass rm

Available services:
1. github
2. aws
Select service: 2

Available identifiers:
1. access_key
2. secret_key
Select identifier: 1

Remove credential for aws/access_key? (y/n): y
✅ Credential removed successfully
```

### Test 3: With Flags (No Prompts)
```bash
vlt_go pass edit -S github -I work
New secret: ******
✅ Credential updated successfully

vlt_go pass rm -S aws -I secret_key
Remove credential for aws/secret_key? (y/n): y
✅ Credential removed successfully
```

### Test 4: No Credentials
```bash
vlt_go pass edit
❌ Error: no credentials found

vlt_go pass rm
❌ Error: no credentials found
```

## Command Comparison

### All Commands with Interactive Selection

**Add (with create new option):**
```bash
vlt_go pass add
Existing services:
1. github
2. Create new service
```

**Get/Edit/Remove (existing only):**
```bash
vlt_go pass get
vlt_go pass edit  
vlt_go pass rm

Available services:
1. github
2. aws
# (no "Create new" option)
```

## Benefits Summary
- 🎯 **Consistent UX** - All commands work the same way
- 🚀 **Faster** - Select instead of type
- 🔍 **Discoverable** - See what you have
- ✅ **Reliable** - No typos or errors
- 💡 **Intuitive** - Easy to learn and use
