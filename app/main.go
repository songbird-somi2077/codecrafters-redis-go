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
var stringStore = make(map[string]string)
var listStore = make(map[string][]string)
var chanStore = make(map[string][]chan string)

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
		args, err := readArray(r)
		var resp []byte
		if err != nil {
			break
		}
		if len(args) == 0 {
			conn.Write(encodeError("no command"))
			continue
		}
		switch strings.ToLower(args[0]) {
		case "echo":
			resp = handleEcho(args)
		case "ping":
			resp = handlePing()
		case "set":
			resp = handleSet(stringStore, args)
		case "get":
			resp = handleGet(stringStore, args)
		case "rpush":
			resp = handleRPush(listStore, chanStore, args)
		case "lpush":
			resp = handleLPush(listStore, chanStore, args)
		case "lpop":
			resp = handleLPop(listStore, args)
		case "blpop":
			resp = handleBlPop(listStore, chanStore, args)
		case "lrange":
			resp = handleLRange(listStore, args)
		case "llen":
			resp = handleLLen(listStore, args)
		case "type":
			resp = handleType(stringStore, args)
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
