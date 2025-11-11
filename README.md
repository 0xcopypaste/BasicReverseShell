# Go Reverse Shell

A simple reverse shell implementation in Go with client and server components.

## Components

### Server
- Listens on 0.0.0.0:4444 for incoming connections
- Provides interactive CLI interface for sending commands
- Displays output from remote shell

### Client
- Connects to server at 127.0.0.1:4444
- Spawns local shell (cmd.exe on Windows, /bin/sh on Linux)
- Automatically retries connection if lost
- Runs in background with status messages

## Usage

1. Build the executables:
   ```bash
   cd server && go build -o server.exe server.go
   cd client && go build -o client.exe client.go
   ```

2. Run the server:
   ```bash
   ./server/server.exe
   ```

3. Run the client (in another terminal):
   ```bash
   ./client/client.exe
   ```

4. When connected, type commands in the server terminal.

5. Type `exit` to close the connection.

## Features

- Cross-platform (Windows/Linux)
- Automatic reconnection
- Interactive command interface
- Real-time output display

## Security Note

This is a basic implementation for educational purposes. Use responsibly and only in controlled environments.