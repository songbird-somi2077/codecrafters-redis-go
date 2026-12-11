package main

import (
	"bufio"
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
var dbList = make(map[string][]string)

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
		if err != nil {
			break
		}
		if len(commands) == 0 {
			conn.Write(encodeError("no command"))
			continue
		}
		switch strings.ToLower(commands[0]) {
		case "echo":
			if len(commands) != 2 {
				conn.Write(encodeError("wrong number of arguments for 'echo' command"))
				continue
			}
			conn.Write(encodeBulkString(commands[1]))
		case "ping":
			conn.Write(encodeSimpleString("PONG"))
		case "set":
			if len(commands) != 3 && len(commands) != 5 {
				conn.Write(encodeError("wrong number of arguments for 'set' command"))
				continue
			}
			if len(commands) == 5 && strings.ToLower(commands[3]) != "px" {
				conn.Write(encodeError("wrong option for 'set' command"))
				continue
			}
			if len(commands) == 5 {
				sec, err := strconv.Atoi(commands[4])
				if err != nil {
					conn.Write(encodeError(err.Error()))
					continue
				}
				if sec <= 0 {
					conn.Write(encodeError("expected positive second for option"))
					continue
				}
				db[commands[1]] = commands[2]
				go func() {
					time.Sleep(time.Duration(sec) * time.Millisecond)
					delete(db, commands[1])
				}()
			} else if len(commands) == 3 {
				db[commands[1]] = commands[2]
			}
			conn.Write(encodeSimpleString("OK"))

		case "get":
			if len(commands) != 2 {
				conn.Write(encodeError("wrong number of arguments for 'get' command"))
				continue
			}
			str, ok := db[commands[1]]
			if !ok {
				conn.Write([]byte("$-1\r\n"))
			} else {
				conn.Write(encodeBulkString(str))
			}
		case "rpush":
			if len(commands) < 3 {
				conn.Write(encodeError("wrong number of arguments for 'rpush' command"))
				continue
			}
			for i := 2; i < len(commands); i++ {
				dbList[commands[1]] = append(dbList[commands[1]], commands[i])
			}
			conn.Write(encodeInteger(len(dbList[commands[1]])))
		case "lrange":
			if len(commands) < 3 {
				conn.Write(encodeError("wrong number of arguments for 'lrange' command"))
				continue
			}

			l, err := strconv.Atoi(commands[2])
			if err != nil {
				conn.Write(encodeError(err.Error()))
				continue
			}
			if l >= len(dbList[commands[1]]) {
				conn.Write([]byte("*0\r\n"))
				continue
			}
			if l < 0 {
				l = max(0, len(dbList[commands[1]])+l)
			}
			r, err := strconv.Atoi(commands[3])
			if err != nil {
				conn.Write(encodeError(err.Error()))
				continue
			}
			if r < 0 {
				r = max(0, len(dbList[commands[1]])+r)
			}
			if l > r {
				conn.Write([]byte("*0\r\n"))
				continue
			}
			r = min(r, len(dbList[commands[1]])-1)
			conn.Write(encodeArray(dbList[commands[1]][l : r+1]))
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
