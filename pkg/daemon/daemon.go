//go:build !windows

package daemon

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	SessionTimeout = 5 * time.Minute
)

type Session struct {
	Password  string
	ExpiresAt time.Time
}

type Daemon struct {
	session  *Session
	mu       sync.RWMutex
	listener net.Listener
}

type Request struct {
	Action   string `json:"action"`
	Password string `json:"password,omitempty"`
}

type Response struct {
	Success  bool   `json:"success"`
	Password string `json:"password,omitempty"`
	Message  string `json:"message,omitempty"`
}

func GetSocketPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	socketDir := filepath.Join(homeDir, ".vlt")
	if err := os.MkdirAll(socketDir, 0700); err != nil {
		return "", err
	}
	return filepath.Join(socketDir, "vlt_cred_manager.sock"), nil
}

func NewDaemon() *Daemon {
	return &Daemon{
		session: nil,
	}
}

func (d *Daemon) storePassword(password string) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.session = &Session{
		Password:  password,
		ExpiresAt: time.Now().Add(SessionTimeout),
	}
}

func (d *Daemon) getPassword() (string, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.session == nil {
		return "", false
	}

	if time.Now().After(d.session.ExpiresAt) {
		d.session = nil
		return "", false
	}

	// Extend session timeout on each access
	d.session.ExpiresAt = time.Now().Add(SessionTimeout)
	return d.session.Password, true
}

func (d *Daemon) handleConnection(conn net.Conn) {
	defer conn.Close()

	scanner := bufio.NewScanner(conn)
	if !scanner.Scan() {
		return
	}

	var req Request
	if err := json.Unmarshal(scanner.Bytes(), &req); err != nil {
		log.Printf("Error unmarshaling request: %v", err)
		return
	}

	var resp Response

	switch req.Action {
	case "store":
		if req.Password == "" {
			resp = Response{Success: false, Message: "Missing password"}
		} else {
			d.storePassword(req.Password)
			resp = Response{Success: true, Message: "Password stored"}
		}
	case "get":
		if password, ok := d.getPassword(); ok {
			resp = Response{Success: true, Password: password}
		} else {
			resp = Response{Success: false, Message: "Session not found or expired"}
		}
	default:
		resp = Response{Success: false, Message: "Unknown action"}
	}

	jsonResp, _ := json.Marshal(resp)
	fmt.Fprintf(conn, "%s\n", jsonResp)
}

func (d *Daemon) Start(socketPath string) error {
	os.Remove(socketPath)

	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		return fmt.Errorf("failed to create listener: %w", err)
	}
	d.listener = listener

	if err := os.Chmod(socketPath, 0600); err != nil {
		return fmt.Errorf("failed to set socket permissions: %w", err)
	}

	log.Printf("Daemon listening on %s", socketPath)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Error accepting connection: %v", err)
			continue
		}
		go d.handleConnection(conn)
	}
}

func (d *Daemon) Stop() error {
	if d.listener != nil {
		return d.listener.Close()
	}
	return nil
}
