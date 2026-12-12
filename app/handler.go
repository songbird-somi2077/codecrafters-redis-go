package main

import (
	"strconv"
	"strings"
	"time"
)

var NULL_BULK_STRING = "$-1\r\n"

func handleEcho(commands []string) []byte {
	if len(commands) != 2 {
		return (encodeError("wrong number of arguments for 'echo' command"))
	}
	return encodeBulkString(commands[1])
}

func handlePing() []byte {
	return encodeSimpleString("PONG")
}

func handleSet(db map[string]string, commands []string) []byte {
	if len(commands) != 3 && len(commands) != 5 {
		return encodeError("wrong number of arguments for 'set' command")
	}
	if len(commands) == 5 && strings.ToLower(commands[3]) != "px" {
		return encodeError("wrong option for 'set' command")
	}
	if len(commands) == 5 {
		sec, err := strconv.Atoi(commands[4])
		if err != nil {
			return encodeError(err.Error())
		}
		if sec <= 0 {
			return encodeError("expected positive second for option")
		}
		db[commands[1]] = commands[2]
		go func() {
			time.Sleep(time.Duration(sec) * time.Millisecond)
			delete(db, commands[1])
		}()
	} else if len(commands) == 3 {
		db[commands[1]] = commands[2]
	}
	return encodeSimpleString("OK")
}

func handleGet(db map[string]string, commands []string) []byte {
	if len(commands) != 2 {
		return encodeError("wrong number of arguments for 'get' command")
	}
	str, ok := db[commands[1]]
	if !ok {
		return []byte("$-1\r\n")
	} else {
		return encodeBulkString(str)
	}
}

func handleRpush(dbList map[string][]string, commands []string) []byte {
	if len(commands) < 3 {
		return encodeError("wrong number of arguments for 'rpush' command")
	}
	for i := 2; i < len(commands); i++ {
		dbList[commands[1]] = append(dbList[commands[1]], commands[i])
	}
	return encodeInteger(len(dbList[commands[1]]))
}

func handleLpush(dbList map[string][]string, commands []string) []byte {
	if len(commands) < 3 {
		return encodeError("wrong number of arguments for 'lpush' command")
	}
	for _, elem := range commands[2:] {
		dbList[commands[1]] = append([]string{elem}, dbList[commands[1]]...)
	}
	return encodeInteger(len(dbList[commands[1]]))
}

func handleLpop(dbList map[string][]string, commands []string) []byte {
	if len(commands) < 2 {
		return encodeError("wrong number of arguments for 'lpop' command")
	}
	list := dbList[commands[1]]
	if len(list) == 0 {
		return []byte(NULL_BULK_STRING)
	}
	ret := list[0]
	dbList[commands[1]] = list[1:]
	return encodeBulkString(ret)
}

func handleLrange(dbList map[string][]string, commands []string) []byte {
	if len(commands) != 4 {
		return encodeError("wrong number of arguments for 'lrange' command")
	}

	l, err := strconv.Atoi(commands[2])
	if err != nil {
		return encodeError(err.Error())
	}
	if l >= len(dbList[commands[1]]) {
		return []byte("*0\r\n")
	}
	if l < 0 {
		l = max(0, len(dbList[commands[1]])+l)
	}
	r, err := strconv.Atoi(commands[3])
	if err != nil {
		return encodeError(err.Error())
	}
	if r < 0 {
		r = max(0, len(dbList[commands[1]])+r)
	}
	if l > r {
		return []byte("*0\r\n")
	}
	r = min(r, len(dbList[commands[1]])-1)
	return encodeArray(dbList[commands[1]][l : r+1])
}

func handleLlen(dbList map[string][]string, commands []string) []byte {
	if len(commands) < 2 {
		return encodeError("wrong number of arguments for 'llen' command")
	}
	return encodeInteger(len(dbList[commands[1]]))
}
