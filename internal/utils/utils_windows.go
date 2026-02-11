//go:build windows

package utils

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"syscall"

	"github.com/Microsoft/go-winio"
	"github.com/atotto/clipboard"
	"golang.org/x/term"
)

func ReadPassword(prompt string) (string, error) {
	fmt.Print(prompt)
	bytePassword, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	if err != nil {
		return "", err
	}
	return string(bytePassword), nil
}

func ReadInput(prompt string) (string, error) {
	fmt.Print(prompt)
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(input), nil
}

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

func CopyToClipboard(text string) error {
	return clipboard.WriteAll(text)
}

func Confirm(prompt string) bool {
	fmt.Printf("%s (y/n): ", prompt)
	reader := bufio.NewReader(os.Stdin)
	response, err := reader.ReadString('\n')
	if err != nil {
		return false
	}
	response = strings.ToLower(strings.TrimSpace(response))
	return response == "y" || response == "yes"
}

type DaemonRequest struct {
	Action   string `json:"action"`
	Password string `json:"password,omitempty"`
}

type DaemonResponse struct {
	Success  bool   `json:"success"`
	Password string `json:"password,omitempty"`
	Message  string `json:"message,omitempty"`
}

func SendToDaemon(pipePath string, req DaemonRequest) (*DaemonResponse, error) {
	conn, err := winio.DialPipe(pipePath, nil)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	reqJSON, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	if _, err := fmt.Fprintf(conn, "%s\n", reqJSON); err != nil {
		return nil, err
	}

	scanner := bufio.NewScanner(conn)
	if !scanner.Scan() {
		return nil, fmt.Errorf("no response from daemon")
	}

	var resp DaemonResponse
	if err := json.Unmarshal(scanner.Bytes(), &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}
