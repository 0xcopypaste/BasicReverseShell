package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"os"
)

func main() {
	ln, err := net.Listen("tcp", "0.0.0.0:4444")
	if err != nil {
		panic(err)
	}
	defer ln.Close()

	fmt.Println("Server listening on 0.0.0.0:4444")

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		fmt.Printf("New connection from %s\n", conn.RemoteAddr().String())
		handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	fmt.Println("Connected to client. Type commands to send to remote shell:")
	fmt.Println("Type 'exit' to close connection.")

	reader := bufio.NewReader(os.Stdin)
	go func() {
		io.Copy(os.Stdout, conn)
	}()

	for {
		fmt.Print("$ ")
		input, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		input = input[:len(input)-1]

		if input == "exit" {
			break
		}

		_, err = conn.Write([]byte(input + "\n"))
		if err != nil {
			fmt.Println("Error sending command:", err)
			break
		}
	}
	fmt.Println("Connection closed.")
}
