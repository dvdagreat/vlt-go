package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/dvdagreat/vlt-go/pkg/daemon"
)

func main() {
	d := daemon.NewDaemon()

	socketPath, err := daemon.GetSocketPath()
	if err != nil {
		log.Fatalf("Failed to get socket path: %v", err)
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Println("\nShutting down daemon...")
		d.Stop()
		os.Exit(0)
	}()

	fmt.Println("Starting vlt_daemon...")
	fmt.Println("Credentials will be cached for 5 minutes")
	fmt.Println("Press Ctrl+C to stop")

	if err := d.Start(socketPath); err != nil {
		log.Fatalf("Daemon error: %v", err)
	}
}
