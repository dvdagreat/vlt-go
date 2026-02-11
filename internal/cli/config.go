package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/dvdagreat/vlt-go/internal/utils"
	"github.com/dvdagreat/vlt-go/pkg/crypto"
	"github.com/dvdagreat/vlt-go/pkg/storage"
)

const (
	MasterPasswordKey = "vlt_master_password"
	SaltKey           = "vlt_master_salt"
)

func getPlatformKeyringService() string {
	return "vlt-go"
}

func HandleConfigPurge() error {
	if !utils.Confirm("This will delete all your stored credentials. Are you sure?") {
		fmt.Println("Operation cancelled")
		return nil
	}

	vaultPath, err := storage.GetVaultPath()
	if err != nil {
		return fmt.Errorf("failed to get vault path: %w", err)
	}

	// Remove vault database
	if err := os.Remove(vaultPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove vault: %w", err)
	}

	// Remove salt file
	saltPath := filepath.Join(filepath.Dir(vaultPath), "salt")
	if err := os.Remove(saltPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove salt: %w", err)
	}

	fmt.Println("Vault purged successfully")
	return nil
}

func HandleConfigResetPassword() error {
	vaultPath, err := storage.GetVaultPath()
	if err != nil {
		return fmt.Errorf("failed to get vault path: %w", err)
	}

	if _, err := os.Stat(vaultPath); os.IsNotExist(err) {
		return fmt.Errorf("vault does not exist. Please create credentials first")
	}

	store, err := storage.NewStore(vaultPath)
	if err != nil {
		return fmt.Errorf("failed to open store: %w", err)
	}
	defer store.Close()

	oldPassword, err := utils.ReadPassword("Enter current master password: ")
	if err != nil {
		return err
	}

	newPassword, err := utils.ReadPassword("Enter new master password: ")
	if err != nil {
		return err
	}

	confirmPassword, err := utils.ReadPassword("Confirm new master password: ")
	if err != nil {
		return err
	}

	if newPassword != confirmPassword {
		return fmt.Errorf("passwords do not match")
	}

	saltPath := filepath.Join(filepath.Dir(vaultPath), "salt")
	saltData, err := os.ReadFile(saltPath)
	if err != nil {
		return fmt.Errorf("failed to read salt: %w", err)
	}

	oldCrypto, err := crypto.NewCryptoHandler(oldPassword, saltData)
	if err != nil {
		return err
	}

	credentials, err := store.GetBatchCredentials(1000, 0)
	if err != nil {
		return fmt.Errorf("failed to retrieve credentials: %w", err)
	}

	var decryptedCreds []struct {
		Service    string
		Identifier string
		Secret     string
	}

	for _, cred := range credentials {
		plaintext, err := oldCrypto.Decrypt(cred.Secret, cred.Nonce)
		if err != nil {
			return fmt.Errorf("failed to decrypt credentials (wrong password?): %w", err)
		}
		decryptedCreds = append(decryptedCreds, struct {
			Service    string
			Identifier string
			Secret     string
		}{cred.Service, cred.Identifier, plaintext})
	}

	newSalt, err := crypto.GenerateSalt()
	if err != nil {
		return err
	}

	newCrypto, err := crypto.NewCryptoHandler(newPassword, newSalt)
	if err != nil {
		return err
	}

	for _, cred := range decryptedCreds {
		ciphertext, nonce, err := newCrypto.Encrypt(cred.Secret)
		if err != nil {
			return fmt.Errorf("failed to encrypt credentials: %w", err)
		}
		if err := store.UpdateCredential(cred.Service, cred.Identifier, ciphertext, nonce); err != nil {
			return fmt.Errorf("failed to update credential: %w", err)
		}
	}

	if err := os.WriteFile(saltPath, newSalt, 0600); err != nil {
		return fmt.Errorf("failed to save new salt: %w", err)
	}

	fmt.Println("Master password reset successfully")
	return nil
}
