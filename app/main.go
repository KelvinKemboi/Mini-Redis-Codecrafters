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
		fmt.Println("Received message: ", message)
		if strings.Contains(strings.ToUpper(message), "PING") { // check if the message contains "PING"
			conn.Write([]byte("+PONG\r\n"))
		} else {
			conn.Write([]byte("-ERR unknown command\r\n"))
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
