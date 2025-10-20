package main

import (
	"fmt"
	"time"

	"github.com/dosgo/castX/scrcpy"
)

func main() {

	scrcpyClient := scrcpy.NewScrcpyClient(8083, "test11", "", "1234561")
	scrcpyClient.StartClient()

	// Wait for server to initialize, then auto-connect to ADB
	time.Sleep(2 * time.Second)
	fmt.Println("\n→ Auto-connecting to ADB device on localhost:5555...")
	err := scrcpyClient.AutoConnectAdb("localhost", 5555, "")
	if err != nil {
		fmt.Printf("✗ Auto-connect failed: %v\n", err)
		fmt.Println("  Try connecting manually from the web UI")
	} else {
		fmt.Println("✓ Scrcpy server started!")
	}

	fmt.Scanln()
}
