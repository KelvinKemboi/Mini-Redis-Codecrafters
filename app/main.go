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

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	// Uncomment the code below to pass the first stage
	// socket(listen) -> accept connection -> read message -> write response -> close connection
	l, err := net.Listen("tcp", "0.0.0.0:6379") //create a socket and bind it to port 6379
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}
	conn, err := l.Accept() // activates when the connection is established
	if err != nil {
		fmt.Println("Error accepting connection: ", err.Error())
		os.Exit(1)
	}
	for{
		// ping to receive pong
		buf := make([]byte, 1024)
		n, err := conn.Read(buf)
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Println("Error reading from connection: ", err.Error())
			os.Exit(1)
		}
		message := string(buf[:n])
		fmt.Println("Received message: ", message)
		// Clients send RESP, e.g. "*1\r\n$4\r\nPING\r\n", so match loosely for now.
		if strings.Contains(strings.ToUpper(message), "PING") {
			conn.Write([]byte("+PONG\r\n")) // RESP simple string
		} else {
			conn.Write([]byte("-ERR unknown command\r\n")) // RESP error
		}
	}
	conn.Close()
	l.Close()
}
