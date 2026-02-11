package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/dvdagreat/vlt-go/internal/utils"
	"github.com/dvdagreat/vlt-go/pkg/crypto"
	"github.com/dvdagreat/vlt-go/pkg/daemon"
	"github.com/dvdagreat/vlt-go/pkg/storage"
)

func getMasterPassword() (string, error) {
	socketPath, err := daemon.GetSocketPath()
	if err == nil {
		req := utils.DaemonRequest{
			Action: "get",
		}
		resp, err := utils.SendToDaemon(socketPath, req)
		if err == nil && resp.Success {
			return resp.Password, nil
		}
	}

	password, err := utils.ReadPassword("Enter master password: ")
	if err != nil {
		return "", err
	}

	socketPath, err = daemon.GetSocketPath()
	if err == nil {
		req := utils.DaemonRequest{
			Action:   "store",
			Password: password,
		}
		utils.SendToDaemon(socketPath, req)
	}

	return password, nil
}

func ensureVaultInitialized(vaultPath string) error {
	if _, err := os.Stat(vaultPath); os.IsNotExist(err) {
		store, err := storage.NewStore(vaultPath)
		if err != nil {
			return err
		}
		defer store.Close()
		return store.Init()
	}
	return nil
}

func ensureSalt(vaultDir string) ([]byte, error) {
	saltPath := filepath.Join(vaultDir, "salt")
	
	if _, err := os.Stat(saltPath); os.IsNotExist(err) {
		salt, err := crypto.GenerateSalt()
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(saltPath, salt, 0600); err != nil {
			return nil, err
		}
		return salt, nil
	}

	return os.ReadFile(saltPath)
}

func HandlePasswordAdd(service, identifier string) error {
	vaultPath, err := storage.GetVaultPath()
	if err != nil {
		return err
	}

	salt, err := ensureSalt(filepath.Dir(vaultPath))
	if err != nil {
		return err
	}

	// Open store to check existing services
	store, err := storage.NewStore(vaultPath)
	if err != nil {
		return err
	}
	defer store.Close()

	// Always ensure tables exist
	if err := store.Init(); err != nil {
		return fmt.Errorf("failed to initialize vault: %w", err)
	}

	// If service not provided via flag, show selection menu
	if service == "" {
		services, err := store.GetServiceList()
		if err == nil && len(services) > 0 {
			// Show existing services with option to create new
			fmt.Println("\nExisting services:")
			for i, s := range services {
				fmt.Printf("%d. %s\n", i+1, s)
			}
			fmt.Printf("%d. Create new service\n", len(services)+1)

			choice, err := utils.ReadInt("Select service: ")
			if err != nil || choice < 1 || choice > len(services)+1 {
				return fmt.Errorf("invalid choice")
			}

			if choice == len(services)+1 {
				// Create new service
				service, err = utils.ReadInput("New service name: ")
				if err != nil {
					return err
				}
			} else {
				// Use existing service
				service = services[choice-1]
			}
		} else {
			// No existing services, just prompt for name
			service, err = utils.ReadInput("Service: ")
			if err != nil {
				return err
			}
		}
	}

	if identifier == "" {
		identifier, err = utils.ReadInput("Identifier: ")
		if err != nil {
			return err
		}
	}

	secret, err := utils.ReadPassword("Secret: ")
	if err != nil {
		return err
	}

	masterPassword, err := getMasterPassword()
	if err != nil {
		return err
	}

	cryptoHandler, err := crypto.NewCryptoHandler(masterPassword, salt)
	if err != nil {
		return err
	}

	ciphertext, nonce, err := cryptoHandler.Encrypt(secret)
	if err != nil {
		return err
	}

	if err := store.AddCredential(service, identifier, ciphertext, nonce); err != nil {
		return err
	}

	fmt.Println("Credential added successfully")
	return nil
}

func HandlePasswordGet(service, identifier string) error {
	vaultPath, err := storage.GetVaultPath()
	if err != nil {
		return err
	}

	salt, err := ensureSalt(filepath.Dir(vaultPath))
	if err != nil {
		return err
	}

	store, err := storage.NewStore(vaultPath)
	if err != nil {
		return err
	}
	defer store.Close()

	// Ensure table exists
	if err := store.Init(); err != nil {
		return fmt.Errorf("failed to initialize vault: %w", err)
	}

	if service == "" || identifier == "" {
		services, err := store.GetServiceList()
		if err != nil || len(services) == 0 {
			return fmt.Errorf("no credentials found")
		}

		fmt.Println("\nAvailable services:")
		for i, s := range services {
			fmt.Printf("%d. %s\n", i+1, s)
		}

		choice, err := utils.ReadInt("Select service: ")
		if err != nil || choice < 1 || choice > len(services) {
			return fmt.Errorf("invalid choice")
		}
		service = services[choice-1]

		identifiers, err := store.GetIdentifierListByServiceName(service)
		if err != nil || len(identifiers) == 0 {
			return fmt.Errorf("no identifiers found")
		}

		fmt.Println("\nAvailable identifiers:")
		for i, id := range identifiers {
			fmt.Printf("%d. %s\n", i+1, id)
		}

		choice, err = utils.ReadInt("Select identifier: ")
		if err != nil || choice < 1 || choice > len(identifiers) {
			return fmt.Errorf("invalid choice")
		}
		identifier = identifiers[choice-1]
	}

	cred, err := store.GetCredential(service, identifier)
	if err != nil {
		return err
	}

	masterPassword, err := getMasterPassword()
	if err != nil {
		return err
	}

	cryptoHandler, err := crypto.NewCryptoHandler(masterPassword, salt)
	if err != nil {
		return err
	}

	plaintext, err := cryptoHandler.Decrypt(cred.Secret, cred.Nonce)
	if err != nil {
		return fmt.Errorf("failed to decrypt (wrong password?): %w", err)
	}

	if err := utils.CopyToClipboard(plaintext); err != nil {
		fmt.Printf("Secret (clipboard failed): %s\n", plaintext)
	} else {
		fmt.Println("Secret copied to clipboard!")
		go func() {
			time.Sleep(30 * time.Second)
			utils.CopyToClipboard("")
		}()
	}

	return nil
}

func HandlePasswordEdit(service, identifier string) error {
	vaultPath, err := storage.GetVaultPath()
	if err != nil {
		return err
	}

	salt, err := ensureSalt(filepath.Dir(vaultPath))
	if err != nil {
		return err
	}

	store, err := storage.NewStore(vaultPath)
	if err != nil {
		return err
	}
	defer store.Close()

	// Ensure table exists
	if err := store.Init(); err != nil {
		return fmt.Errorf("failed to initialize vault: %w", err)
	}

	// Interactive service selection if not provided via flag
	if service == "" || identifier == "" {
		services, err := store.GetServiceList()
		if err != nil || len(services) == 0 {
			return fmt.Errorf("no credentials found")
		}

		fmt.Println("\nAvailable services:")
		for i, s := range services {
			fmt.Printf("%d. %s\n", i+1, s)
		}

		choice, err := utils.ReadInt("Select service: ")
		if err != nil || choice < 1 || choice > len(services) {
			return fmt.Errorf("invalid choice")
		}
		service = services[choice-1]

		identifiers, err := store.GetIdentifierListByServiceName(service)
		if err != nil || len(identifiers) == 0 {
			return fmt.Errorf("no identifiers found for service: %s", service)
		}

		fmt.Println("\nAvailable identifiers:")
		for i, id := range identifiers {
			fmt.Printf("%d. %s\n", i+1, id)
		}

		choice, err = utils.ReadInt("Select identifier: ")
		if err != nil || choice < 1 || choice > len(identifiers) {
			return fmt.Errorf("invalid choice")
		}
		identifier = identifiers[choice-1]
	}

	newSecret, err := utils.ReadPassword("New secret: ")
	if err != nil {
		return err
	}

	masterPassword, err := getMasterPassword()
	if err != nil {
		return err
	}

	cryptoHandler, err := crypto.NewCryptoHandler(masterPassword, salt)
	if err != nil {
		return err
	}

	ciphertext, nonce, err := cryptoHandler.Encrypt(newSecret)
	if err != nil {
		return err
	}

	if err := store.UpdateCredential(service, identifier, ciphertext, nonce); err != nil {
		return err
	}

	fmt.Println("Credential updated successfully")
	return nil
}

func HandlePasswordRemove(service, identifier string) error {
	vaultPath, err := storage.GetVaultPath()
	if err != nil {
		return err
	}

	store, err := storage.NewStore(vaultPath)
	if err != nil {
		return err
	}
	defer store.Close()

	// Ensure table exists
	if err := store.Init(); err != nil {
		return fmt.Errorf("failed to initialize vault: %w", err)
	}

	// Interactive service and identifier selection if not provided via flags
	if service == "" || identifier == "" {
		services, err := store.GetServiceList()
		if err != nil || len(services) == 0 {
			return fmt.Errorf("no credentials found")
		}

		fmt.Println("\nAvailable services:")
		for i, s := range services {
			fmt.Printf("%d. %s\n", i+1, s)
		}

		choice, err := utils.ReadInt("Select service: ")
		if err != nil || choice < 1 || choice > len(services) {
			return fmt.Errorf("invalid choice")
		}
		service = services[choice-1]

		identifiers, err := store.GetIdentifierListByServiceName(service)
		if err != nil || len(identifiers) == 0 {
			return fmt.Errorf("no identifiers found for service: %s", service)
		}

		fmt.Println("\nAvailable identifiers:")
		for i, id := range identifiers {
			fmt.Printf("%d. %s\n", i+1, id)
		}

		choice, err = utils.ReadInt("Select identifier: ")
		if err != nil || choice < 1 || choice > len(identifiers) {
			return fmt.Errorf("invalid choice")
		}
		identifier = identifiers[choice-1]
	}

	if !utils.Confirm(fmt.Sprintf("Remove credential for %s/%s?", service, identifier)) {
		fmt.Println("Operation cancelled")
		return nil
	}

	if err := store.DeleteCredential(service, identifier); err != nil {
		return err
	}

	fmt.Println("Credential removed successfully")
	return nil
}
