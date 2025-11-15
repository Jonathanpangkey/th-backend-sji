package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"th-backend-sji/serial-app/sdk"
	"time"
)

func main() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	client, err := sdk.New("/dev/ttys006") 
	if err != nil {
		fmt.Printf("Err: %v\n", err)
		return
	}
	defer func() {
		fmt.Println("Closing serial port...")
		if err := client.Close(); err != nil {
			fmt.Printf("Error closing port: %v\n", err)
		}
		time.Sleep(100 * time.Millisecond)
	}()

	for {
		select {
		case <-sigChan:
			fmt.Println("Received shutdown signal...")
			return
		default:
			fb, err := client.ReceiveEvent()
			if err != nil {
				fmt.Printf("Err: %v\n", err)
				continue
			}

			if fb != "" {
				fmt.Printf("Event: %s\n", fb)  // ✅ Print as string, not HEX!
			}

			time.Sleep(100 * time.Millisecond) // Faster polling
		}
	}
}