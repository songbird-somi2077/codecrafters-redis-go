package main

import (
	"fmt"
	"net"
	"os"
	"strings"
)

// Ensures gofmt doesn't remove the "net" and "os" imports in stage 1 (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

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

		M := make(map[string]string)

		go handleConn(conn, M)
	}
}

func handleConn(conn net.Conn, M map[string]string) {
	buf := make([]byte, 1024)
	for {
		_, err := conn.Read(buf)
		if err != nil {
			break
		}
		parts := strings.Split(string(buf), "\r\n")
		var ret string
		switch parts[2] {
		case "ECHO":
			ret = parts[3] + "\r\n" + parts[4] + "\r\n"
		case "PING":
			ret = "+PONG\r\n"
		case "SET":
			M[parts[4]] = parts[6]
			ret = "+OK\r\n"
		case "GET":
			str, ok := M[parts[4]]
			if !ok {
				ret = "$-1\r\n"
			} else {
				ret = "$" + fmt.Sprint(len(str)) + "\r\n" + str + "\r\n"
			}
		}

		conn.Write([]byte(ret))
	}
}
