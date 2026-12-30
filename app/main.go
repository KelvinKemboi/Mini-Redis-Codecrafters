package main

import (
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"sync"
)

// store holds every key/value pair. It lives outside handleConnection so all
// commands, from every client, see the same data.
var (
	store = make(map[string]string)
	mu    sync.Mutex // guards store: client goroutines must take turns using it
)

func handleConnection(conn net.Conn) {
	defer conn.Close()
	buf := make([]byte, 1024) // buffer to hold incoming data, reused for each read
	for {
		n, err := conn.Read(buf) // read data from the connection
		if err == io.EOF {       // client closed the connection
			fmt.Println("Client closed the connection.")
			break
		}
		if err != nil {
			fmt.Println("Error reading from connection: ", err.Error())
			return
		}
		message := string(buf[:n]) // convert bytes to string
		// implement RESP
		if strings.HasPrefix(message, "*") {
			// split the message into lines
			lines := strings.Split(message, "\r\n")
			if len(lines) < 3 {
				response := "-ERR invalid command\r\n"
				conn.Write([]byte(response))
				continue
			}
			// get the command and arguments
			command := strings.ToUpper(lines[2])

			// keep only the values (indexes 4, 6, 8, ...), skipping the "$N" length
			// lines, so args[0] is the first real argument
			args := []string{}
			for i := 4; i < len(lines); i += 2 {
				args = append(args, lines[i])
			}

			// handle the command
			switch command {
			case "PING":
				response := "+PONG\r\n"
				conn.Write([]byte(response))
			case "ECHO":
				if len(args) < 1 {
					response := "-ERR wrong number of arguments for 'echo' command\r\n"
					conn.Write([]byte(response))
					continue
				}
				response := fmt.Sprintf("$%d\r\n%s\r\n", len(args[0]), args[0])
				conn.Write([]byte(response))
			case "SET":
				if len(args) < 2 {
					response := "-ERR wrong number of arguments for 'set' command\r\n"
					conn.Write([]byte(response))
					continue
				}
				// add to the store then respond with OK
				mu.Lock()
				store[args[0]] = args[1]
				mu.Unlock()
				response := "+OK\r\n"
				conn.Write([]byte(response))
			case "GET":
				if len(args) < 1 {
					response := "-ERR wrong number of arguments for 'get' command\r\n"
					conn.Write([]byte(response))
					continue
				}
				// respond with val for key else nil if key does not exist
				mu.Lock()
				val, exists := store[args[0]]
				mu.Unlock()
				if exists {
					response := fmt.Sprintf("$%d\r\n%s\r\n", len(val), val)
					conn.Write([]byte(response))
				} else {
					response := "$-1\r\n"
					conn.Write([]byte(response))
				}
			default:
				response := fmt.Sprintf("-ERR unknown command '%s'\r\n", command)
				conn.Write([]byte(response))
			}
		} else {
			// Handle simple string or other types
			response := "+OK\r\n"
			conn.Write([]byte(response))
		}
	}
}

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	// socket(listen) -> accept connection -> read message -> write response -> close connection
	// handling multiple clients
	listener, err := net.Listen("tcp", ":6379")
	if err != nil {
		fmt.Println("Error starting server: ", err.Error())
		os.Exit(1)
	}
	defer listener.Close()
	fmt.Println("Server is listening on port 6379...")
	for {
		clientConn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			continue
		}
		go handleConnection(clientConn)
	}
}
