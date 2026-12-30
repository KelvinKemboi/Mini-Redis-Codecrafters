package main

import (
	"fmt"
	"net"
	"os"
	"strings"
	"io"
)

// Ensures gofmt doesn't remove the "net" and "os" imports in stage 1 (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

func handleConnection(conn net.Conn) {
	defer conn.Close()
	for {
		buf := make([]byte, 1024) // buffer to hold incoming data
		n, err := conn.Read(buf) // read data from the connection
		if err == io.EOF { // client closed the connection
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
			args := lines[3 : len(lines)-1]

			// dicionary to hold the arguments
			argMap := make(map[string]string)
			// handle the command
			switch command {
				case "PING":
					response := "+PONG\r\n"
					conn.Write([]byte(response))
				case "ECHO":
					if len(args) < 2 {
						response := "-ERR wrong number of arguments for 'echo' command\r\n"
						conn.Write([]byte(response))
						continue
					}
					response := fmt.Sprintf("$%d\r\n%s\r\n", len(args[1]), args[1])
					conn.Write([]byte(response))
				case "SET":
					if len(args) < 3 {
						response := "-ERR wrong number of arguments for 'set' command\r\n"
						conn.Write([]byte(response))
						continue
					}
					// add to dictionary then respond with OK
					argMap[args[1]] = args[2]
					response := "+OK\r\n"
					conn.Write([]byte(response))
				case "GET":
					if len(args) < 2 {
						response := "-ERR wrong number of arguments for 'get' command\r\n"
						conn.Write([]byte(response))
						continue
					}
					// respond with val for key else nil if key does not exist
					val, exists := argMap[args[1]]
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

	// Uncomment the code below to pass the first stage
	// socket(listen) -> accept connection -> read message -> write response -> close connection
	// handling multiple clients
	conn, err := net.Listen("tcp", ":6379")
	if err != nil {
		fmt.Println("Error starting server: ", err.Error())
		os.Exit(1)
	}
	defer conn.Close()
	fmt.Println("Server is listening on port 6379...")
	for {
		clientConn, err := conn.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			continue
		}
		go handleConnection(clientConn)
	}
}
