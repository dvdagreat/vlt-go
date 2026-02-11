# Service Selection Improvement for `pass add`

## Change
Updated `vlt_go pass add` to show existing services as a selectable list, with an option to create a new service.

## Before
```bash
vlt_go pass add
Service: github        # Had to manually type, no hint of existing services
Identifier: user2
```

**Problem:** Users had to remember exact service names or risk creating duplicates (e.g., "GitHub" vs "github" vs "GITHUB").

## After
```bash
vlt_go pass add

Existing services:
1. github
2. aws
3. gitlab
4. Create new service
Select service: 1      # Choose existing service

Identifier: user2      # Free text input (correct)
Secret: ******
```

Or create a new one:
```bash
vlt_go pass add

Existing services:
1. github
2. aws
3. gitlab
4. Create new service
Select service: 4      # Create new

New service name: docker
Identifier: username
Secret: ******
```

## Implementation

### Service Selection (Interactive)
Shows list of existing services + "Create new service" option:
- User can select an existing service (consistency)
- User can create a new service (flexibility)
- Prevents typos and duplicate service names

### Identifier Input (Text)
Remains as free text input:
- Identifiers are unique per service
- No need to show list (you're adding a NEW one)
- Fast input without navigation

### With Flags (Direct)
Still works as before:
```bash
vlt_go pass add -S github -I user3
# Skips menu, adds directly
```

## Code Changes

```go
func HandlePasswordAdd(service, identifier string) error {
    // ... setup ...
    
    // Open store early to check existing services
    store, err := storage.NewStore(vaultPath)
    defer store.Close()
    store.Init()

    if service == "" {
        services, err := store.GetServiceList()
        
        if len(services) > 0 {
            // Show menu with existing services + "Create new"
            fmt.Println("\nExisting services:")
            for i, s := range services {
                fmt.Printf("%d. %s\n", i+1, s)
            }
            fmt.Printf("%d. Create new service\n", len(services)+1)
            
            choice, _ := utils.ReadInt("Select service: ")
            
            if choice == len(services)+1 {
                // Create new service
                service, _ = utils.ReadInput("New service name: ")
            } else {
                // Use existing service
                service = services[choice-1]
            }
        } else {
            // First credential - just prompt for service name
            service, _ = utils.ReadInput("Service: ")
        }
    }

    // Identifier remains text input
    if identifier == "" {
        identifier, _ = utils.ReadInput("Identifier: ")
    }
    
    // ... rest of function ...
}
```

## User Experience Improvements

### ✅ Better Consistency
- No duplicate services due to typos
- Easier to maintain organized credential structure
- Clear view of existing services

### ✅ Flexible Workflow
- Can add to existing service (common case)
- Can create new service (when needed)
- Both workflows are smooth

### ✅ Smart Defaults
- First time: Simple text input
- Has data: Show helpful menu
- With flags: Direct addition

## Testing

### Test 1: First Credential (No Services Yet)
```bash
vlt_go pass add
Service: github        # Simple text prompt
Identifier: user1
Secret: ******
```

### Test 2: Add to Existing Service
```bash
vlt_go pass add

Existing services:
1. github
2. Create new service
Select service: 1      # Choose github

Identifier: user2      # Add another user to github
Secret: ******
```

### Test 3: Create New Service
```bash
vlt_go pass add

Existing services:
1. github
2. Create new service
Select service: 2      # Create new

New service name: aws
Identifier: access_key
Secret: ******
```

### Test 4: With Flags (No Prompts)
```bash
vlt_go pass add -S gitlab -I username
Secret: ******
# Directly adds to gitlab service
```

## Benefits
- 📊 Better organization (consistent service names)
- 🚀 Faster workflow (no typing exact names)
- 🎯 Fewer errors (no typos in service names)
- 💡 Discoverable (users see what services exist)
- ✅ Still flexible (can create new services)
