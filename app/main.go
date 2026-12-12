package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

// Ensures gofmt doesn't remove the "net" and "os" imports in stage 1 (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit
var db = make(map[string]string)
var list = make(map[string][]string)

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
	r := bufio.NewReader(conn)
	for {
		commands, err := readArray(r)
		var resp []byte
		if err != nil {
			break
		}
		if len(commands) == 0 {
			conn.Write(encodeError("no command"))
			continue
		}
		switch strings.ToLower(commands[0]) {
		case "echo":
			resp = handleEcho(commands)
		case "ping":
			resp = handlePing()
		case "set":
			resp = handleSet(db, commands)
		case "get":
			resp = handleGet(db, commands)
		case "rpush":
			resp = handleRpush(list, commands)
		case "lpush":
			resp = handleLpush(list, commands)
		case "lpop":
			resp = handleLpop(list, commands)
		case "lrange":
			resp = handleLrange(list, commands)
		case "llen":
			resp = handleLlen(list, commands)
		default:
			resp = encodeError("no command")
		}

		conn.Write(resp)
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

func encodeArray(arr []string) []byte {
	n := len(arr)
	ret := fmt.Sprintf("*%d\r\n", n)
	for i := 0; i < n; i++ {
		ret += fmt.Sprintf("$%d\r\n%s\r\n", len(arr[i]), arr[i])
	}
	return []byte(ret)
}

func encodeError(str string) []byte {
	return []byte("-ERR " + str + "\r\n")
}
