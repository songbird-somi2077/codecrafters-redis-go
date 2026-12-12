package main

import (
	"strconv"
	"strings"
	"time"
)

const nullBulkString = "$-1\r\n"

func handleEcho(args []string) []byte {
	if len(args) != 2 {
		return (encodeError("wrong number of arguments for 'echo' args"))
	}
	return encodeBulkString(args[1])
}

func handlePing() []byte {
	return encodeSimpleString("PONG")
}

func handleSet(stringStore map[string]string, args []string) []byte {
	if len(args) != 3 && len(args) != 5 {
		return encodeError("wrong number of arguments for 'set' args")
	}
	if len(args) == 5 && strings.ToLower(args[3]) != "px" {
		return encodeError("wrong option for 'set' args")
	}
	if len(args) == 5 {
		ms, err := strconv.Atoi(args[4])
		if err != nil {
			return encodeError(err.Error())
		}
		if ms <= 0 {
			return encodeError("expected positive second for option")
		}
		stringStore[args[1]] = args[2]
		go func() {
			time.Sleep(time.Duration(ms) * time.Millisecond)
			delete(stringStore, args[1])
		}()
	} else if len(args) == 3 {
		stringStore[args[1]] = args[2]
	}
	return encodeSimpleString("OK")
}

func handleGet(stringStore map[string]string, args []string) []byte {
	if len(args) != 2 {
		return encodeError("wrong number of arguments for 'get' args")
	}
	val, ok := stringStore[args[1]]
	if !ok {
		return []byte(nullBulkString)
	} else {
		return encodeBulkString(val)
	}
}

func handleRPush(listStore map[string][]string, args []string) []byte {
	if len(args) < 3 {
		return encodeError("wrong number of arguments for 'rpush' args")
	}
	for i := 2; i < len(args); i++ {
		listStore[args[1]] = append(listStore[args[1]], args[i])
	}
	return encodeInteger(len(listStore[args[1]]))
}

func handleLPush(listStore map[string][]string, args []string) []byte {
	if len(args) < 3 {
		return encodeError("wrong number of arguments for 'lpush' args")
	}
	for _, elem := range args[2:] {
		listStore[args[1]] = append([]string{elem}, listStore[args[1]]...)
	}
	return encodeInteger(len(listStore[args[1]]))
}

func handleLPop(listStore map[string][]string, args []string) []byte {
	if len(args) < 2 || len(args) > 3 {
		return encodeError("wrong number of arguments for 'lpop' args")
	}

	list := listStore[args[1]]
	if len(list) == 0 {
		return []byte(nullBulkString)
	}
	if len(args) == 2 {
		popped := listStore[args[1]][0]
		listStore[args[1]] = list[1:]
		return encodeBulkString(popped)
	}
	pivot, err := strconv.Atoi(args[2])
	if err != nil {
		return encodeError(err.Error())
	}
	popped := list[:pivot]
	listStore[args[1]] = list[pivot:]
	return encodeArray(popped)
}

func handleLRange(listStore map[string][]string, args []string) []byte {
	if len(args) != 4 {
		return encodeError("wrong number of arguments for 'lrange' args")
	}

	start, err := strconv.Atoi(args[2])
	if err != nil {
		return encodeError(err.Error())
	}
	if start >= len(listStore[args[1]]) {
		return []byte("*0\r\n")
	}
	if start < 0 {
		start = max(0, len(listStore[args[1]])+start)
	}
	stop, err := strconv.Atoi(args[3])
	if err != nil {
		return encodeError(err.Error())
	}
	if stop < 0 {
		stop = max(0, len(listStore[args[1]])+stop)
	}
	if start > stop {
		return []byte("*0\r\n")
	}
	stop = min(stop, len(listStore[args[1]])-1)
	return encodeArray(listStore[args[1]][start : stop+1])
}

func handleLLen(listStore map[string][]string, args []string) []byte {
	if len(args) < 2 {
		return encodeError("wrong number of arguments for 'llen' args")
	}
	return encodeInteger(len(listStore[args[1]]))
}
