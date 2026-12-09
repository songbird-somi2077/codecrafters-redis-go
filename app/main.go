package main

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

// Ensures gofmt doesn't remove the "net" and "os" imports in stage 1 (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit
var db = make(map[string]string)
var db_list = make(map[string][]string)

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	l, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}
	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}

		go handleConn(conn)
	}
}

func handleConn(conn net.Conn) {
	defer conn.Close()
	buf := make([]byte, 1024)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			break
		}
		parts := strings.Split(string(buf[:n]), "\r\n")
		switch strings.ToLower(parts[2]) {
		case "echo":
			conn.Write(encodeBulkString(parts[4]))
		case "ping":
			conn.Write(encodeSimpleString("PONG"))
		case "set":
			db[parts[4]] = parts[6]
			if len(parts) > 8 && strings.ToLower(parts[8]) == "px" {
				go func() {
					sec, _ := strconv.Atoi(parts[10])
					time.Sleep(time.Duration(sec) * time.Millisecond)
					delete(db, parts[4])
				}()
			}
			conn.Write(encodeSimpleString("OK"))
		case "get":
			str, ok := db[parts[4]]
			if !ok {
				conn.Write([]byte("$-1\r\n"))
			} else {
				conn.Write(encodeBulkString(str))
			}
		case "rpush":
			db_list[parts[4]] = append(db_list[parts[4]], parts[6])
			conn.Write(encodeInteger(len(db_list[parts[4]])))
		}
	}
}

func encodeSimpleString(str string) []byte {
	return []byte(fmt.Sprintf("+%s\r\n", str))
}

func encodeBulkString(str string) []byte {
	return []byte(fmt.Sprintf("$%d\r\n%s\r\n", len(str), str))
}

func encodeInteger(x int) []byte {
	return []byte(fmt.Sprintf(":%d\r\n", x))
}
