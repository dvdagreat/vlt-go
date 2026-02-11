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
	mu        sync.RWMutex
}

type Daemon struct {
	sessions map[string]*Session
	mu       sync.RWMutex
	listener net.Listener
}

type Request struct {
	Action    string `json:"action"`
	SessionID string `json:"session_id,omitempty"`
	Password  string `json:"password,omitempty"`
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
		sessions: make(map[string]*Session),
	}
}

func (d *Daemon) cleanupExpiredSessions() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		d.mu.Lock()
		now := time.Now()
		for id, session := range d.sessions {
			session.mu.RLock()
			expired := now.After(session.ExpiresAt)
			session.mu.RUnlock()

			if expired {
				delete(d.sessions, id)
			}
		}
		d.mu.Unlock()
	}
}

func (d *Daemon) storePassword(sessionID, password string) {
	d.mu.Lock()
	defer d.mu.Unlock()

	session := &Session{
		Password:  password,
		ExpiresAt: time.Now().Add(SessionTimeout),
	}
	d.sessions[sessionID] = session
}

func (d *Daemon) getPassword(sessionID string) (string, bool) {
	d.mu.RLock()
	session, ok := d.sessions[sessionID]
	d.mu.RUnlock()

	if !ok {
		return "", false
	}

	session.mu.Lock()
	defer session.mu.Unlock()

	if time.Now().After(session.ExpiresAt) {
		d.mu.Lock()
		delete(d.sessions, sessionID)
		d.mu.Unlock()
		return "", false
	}

	session.ExpiresAt = time.Now().Add(SessionTimeout)
	return session.Password, true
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
		if req.SessionID == "" || req.Password == "" {
			resp = Response{Success: false, Message: "Missing session_id or password"}
		} else {
			d.storePassword(req.SessionID, req.Password)
			resp = Response{Success: true, Message: "Password stored"}
		}
	case "get":
		if req.SessionID == "" {
			resp = Response{Success: false, Message: "Missing session_id"}
		} else {
			if password, ok := d.getPassword(req.SessionID); ok {
				resp = Response{Success: true, Password: password}
			} else {
				resp = Response{Success: false, Message: "Session not found or expired"}
			}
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

	go d.cleanupExpiredSessions()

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
