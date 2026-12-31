package main

import (
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// entry type represents a value + expiration time in the key-value store
type entry struct {
	value     string
	expiresAt time.Time
}

var (
	store = make(map[string]entry)    // in-memory key-value store
	lists = make(map[string][]string) // list keys (RPUSH); a key is in store or lists, never both
	mu    sync.Mutex                  // lock guard mutex protection, for both store and lists
)

const wrongType = "-WRONGTYPE Operation against a key holding the wrong kind of value\r\n"

// liveString reports whether key holds a string that hasn't expired.
// An expired key is deleted. The caller must hold mu.
func liveString(key string) (entry, bool) {
	e, exists := store[key]
	if exists && !e.expiresAt.IsZero() && time.Now().After(e.expiresAt) {
		delete(store, key)
		return entry{}, false
	}
	return e, exists
}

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
				e := entry{value: args[1]}
				if len(args) > 2 {
					if strings.ToUpper(args[2]) != "PX" || len(args) < 4 {
						conn.Write([]byte("-ERR syntax error\r\n"))
						continue
					}
					ms, err := strconv.Atoi(args[3])
					if err != nil || ms <= 0 {
						conn.Write([]byte("-ERR invalid expire time in 'set' command\r\n"))
						continue
					}
					e.expiresAt = time.Now().Add(time.Duration(ms) * time.Millisecond)
				}

				// add to the store then respond with OK
				mu.Lock()
				delete(lists, args[0]) // SET replaces the key whatever its type, like Redis
				store[args[0]] = e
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
				_, isList := lists[args[0]]
				e, exists := liveString(args[0]) // an expired key counts as missing
				mu.Unlock()
				if isList {
					conn.Write([]byte(wrongType))
				} else if exists {
					response := fmt.Sprintf("$%d\r\n%s\r\n", len(e.value), e.value)
					conn.Write([]byte(response))
				} else {
					response := "$-1\r\n"
					conn.Write([]byte(response))
				}
			case "RPUSH":
				// RPUSH key element [element ...]: append to the end of the list,
				// creating it if needed, and reply with the new length
				if len(args) < 2 {
					conn.Write([]byte("-ERR wrong number of arguments for 'rpush' command\r\n"))
					continue
				}
				mu.Lock()
				if _, isString := liveString(args[0]); isString {
					mu.Unlock()
					conn.Write([]byte(wrongType))
					continue
				}
				lists[args[0]] = append(lists[args[0]], args[1:]...)
				length := len(lists[args[0]])
				mu.Unlock()
				conn.Write([]byte(fmt.Sprintf(":%d\r\n", length))) // RESP integer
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
