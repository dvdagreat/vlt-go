package storage

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

type CredentialRow struct {
	ID         int64
	Service    string
	Identifier string
	Secret     []byte
	Nonce      []byte
}

type Store struct {
	db *sql.DB
}

func GetVaultPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	vaultDir := filepath.Join(homeDir, ".vlt")
	if err := os.MkdirAll(vaultDir, 0700); err != nil {
		return "", err
	}
	return filepath.Join(vaultDir, "vault.db"), nil
}

func NewStore(dbPath string) (*Store, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return &Store{db: db}, nil
}

func (s *Store) Init() error {
	query := `
	CREATE TABLE IF NOT EXISTS credentials (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		service TEXT NOT NULL,
		identifier TEXT NOT NULL,
		secret BLOB NOT NULL,
		nonce BLOB NOT NULL,
		UNIQUE(service, identifier)
	);
	CREATE INDEX IF NOT EXISTS idx_service ON credentials(service);
	CREATE INDEX IF NOT EXISTS idx_identifier ON credentials(identifier);
	`
	_, err := s.db.Exec(query)
	return err
}

func (s *Store) AddCredential(service, identifier string, secret, nonce []byte) error {
	query := `INSERT INTO credentials (service, identifier, secret, nonce) VALUES (?, ?, ?, ?)`
	_, err := s.db.Exec(query, service, identifier, secret, nonce)
	return err
}

func (s *Store) UpdateCredential(service, identifier string, secret, nonce []byte) error {
	query := `UPDATE credentials SET secret = ?, nonce = ? WHERE service = ? AND identifier = ?`
	result, err := s.db.Exec(query, secret, nonce, service, identifier)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("credential not found")
	}
	return nil
}

func (s *Store) GetCredential(service, identifier string) (*CredentialRow, error) {
	query := `SELECT id, service, identifier, secret, nonce FROM credentials WHERE service = ? AND identifier = ?`
	row := s.db.QueryRow(query, service, identifier)

	var cred CredentialRow
	err := row.Scan(&cred.ID, &cred.Service, &cred.Identifier, &cred.Secret, &cred.Nonce)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("credential not found")
	}
	if err != nil {
		return nil, err
	}
	return &cred, nil
}

func (s *Store) GetBatchCredentials(limit, offset int) ([]CredentialRow, error) {
	query := `SELECT id, service, identifier, secret, nonce FROM credentials LIMIT ? OFFSET ?`
	rows, err := s.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var credentials []CredentialRow
	for rows.Next() {
		var cred CredentialRow
		err := rows.Scan(&cred.ID, &cred.Service, &cred.Identifier, &cred.Secret, &cred.Nonce)
		if err != nil {
			return nil, err
		}
		credentials = append(credentials, cred)
	}
	return credentials, rows.Err()
}

func (s *Store) DeleteCredential(service, identifier string) error {
	query := `DELETE FROM credentials WHERE service = ? AND identifier = ?`
	result, err := s.db.Exec(query, service, identifier)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("credential not found")
	}
	return nil
}

func (s *Store) DeleteAllData() error {
	query := `DELETE FROM credentials`
	_, err := s.db.Exec(query)
	return err
}

func (s *Store) GetServiceList() ([]string, error) {
	query := `SELECT DISTINCT service FROM credentials ORDER BY service`
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var services []string
	for rows.Next() {
		var service string
		if err := rows.Scan(&service); err != nil {
			return nil, err
		}
		services = append(services, service)
	}
	return services, rows.Err()
}

func (s *Store) GetIdentifierListByServiceName(service string) ([]string, error) {
	query := `SELECT identifier FROM credentials WHERE service = ? ORDER BY identifier`
	rows, err := s.db.Query(query, service)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var identifiers []string
	for rows.Next() {
		var identifier string
		if err := rows.Scan(&identifier); err != nil {
			return nil, err
		}
		identifiers = append(identifiers, identifier)
	}
	return identifiers, rows.Err()
}

func (s *Store) Close() error {
	return s.db.Close()
}
