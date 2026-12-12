package main

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	nullBulkString = "$-1\r\n"
	nullArray      = "*-1\r\n"
)

func handleEcho(args []string) []byte {
	if len(args) != 2 {
		return (encodeError("wrong number of arguments for 'echo' command"))
	}
	return encodeBulkString(args[1])
}

func handlePing() []byte {
	return encodeSimpleString("PONG")
}

func handleSet(stringStore map[string]string, args []string) []byte {
	if len(args) != 3 && len(args) != 5 {
		return encodeError("wrong number of arguments for 'set' command")
	}
	if len(args) == 5 && strings.ToLower(args[3]) != "px" {
		return encodeError("wrong option for 'set' command")
	}
	if len(args) == 5 {
		ms, err := strconv.Atoi(args[4])
		if err != nil {
			return encodeError(err.Error())
		}
		if ms <= 0 {
			return encodeError("expected positive time for option")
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
		return encodeError("wrong number of arguments for 'command' args")
	}
	val, ok := stringStore[args[1]]
	if !ok {
		return []byte(nullBulkString)
	} else {
		return encodeBulkString(val)
	}
}

func handleRPush(listStore map[string][]string, chanStore map[string][]chan string, args []string) []byte {
	if len(args) < 3 {
		return encodeError("wrong number of arguments for 'command' args")
	}
	key := args[1]
	n := len(args) - 2
	for i := range n {
		listStore[key] = append(listStore[key], args[i+2])
	}
	cnt := len(listStore[key])
	for range n {
		serveWaiter(listStore, chanStore, key)
	}
	return encodeInteger(cnt)
}

func handleLPush(listStore map[string][]string, chanStore map[string][]chan string, args []string) []byte {
	if len(args) < 3 {
		return encodeError("wrong number of arguments for 'lpush' command")
	}
	key := args[1]
	n := len(args) - 2
	for _, elem := range args[2:] {
		listStore[key] = append([]string{elem}, listStore[key]...)
	}
	cnt := len(listStore[key])
	for range n {
		serveWaiter(listStore, chanStore, key)
	}
	return encodeInteger(cnt)
}

func handleLPop(listStore map[string][]string, args []string) []byte {
	if len(args) < 2 || len(args) > 3 {
		return encodeError("wrong number of arguments for 'lpop' command")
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
	count, err := strconv.Atoi(args[2])
	if err != nil {
		return encodeError(err.Error())
	}
	if count < 0 {
		return encodeError("expected non-negative count")
	}
	if count > len(listStore[args[1]]) {
		count = len(listStore[args[1]])
	}
	popped := list[:count]
	listStore[args[1]] = list[count:]
	return encodeArray(popped)
}

func handleBlPop(stringStore map[string][]string, chanStore map[string][]chan string, args []string) []byte {
	if len(args) != 3 {
		return encodeError("wrong number of arguments for 'blpop' command")
	}
	key := args[1]
	sec, err := strconv.ParseFloat(args[2], 64)
	if err != nil {
		return encodeError(err.Error())
	}
	if sec < 0 {
		return encodeError("expected non-negative time for option")
	}
	if len(stringStore[key]) > 0 {
		val := stringStore[key][0]
		stringStore[key] = stringStore[key][1:]
		return encodeArray([]string{key, val})
	}
	ch := make(chan string, 1)
	chanStore[key] = append(chanStore[key], ch)
	if sec == 0 {
		val := <-ch
		return encodeArray([]string{key, val})
	}
	var res []byte
	select {
	case <-time.After(time.Duration(sec * float64(time.Second))):
		res = []byte(nullArray)
	case val := <-ch:
		res = encodeArray([]string{key, val})
	}
	i := slices.Index(chanStore[key], ch)
	if i != -1 {
		chanStore[key] = slices.Delete(chanStore[key], i, i+1)
	}
	return res
}

func handleLRange(listStore map[string][]string, args []string) []byte {
	if len(args) != 4 {
		return encodeError("wrong number of arguments for 'lrange' command")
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
		return encodeError("wrong number of arguments for 'llen' command")
	}
	return encodeInteger(len(listStore[args[1]]))
}

func handleType(listStore map[string]string, args []string) []byte {
	if len(args) != 2 {
		return encodeError("wrong number of aguments for 'type' command")
	}
	key := args[1]
	val, ok := listStore[key]
	var res []byte
	if !ok {
		res = encodeSimpleString("none")
	} else {
		res = encodeSimpleString(reflect.TypeOf(val).String())
	}
	return res
}

func serveWaiter(listStore map[string][]string, chanStore map[string][]chan string, key string) {
	if len(chanStore[key]) == 0 || len(listStore[key]) == 0 {
		return
	}
	ch := chanStore[key][0]
	val := listStore[key][0]
	listStore[key] = listStore[key][1:]
	chanStore[key] = chanStore[key][1:]
	ch <- val
}
