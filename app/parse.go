package main

import (
	"bufio"
	"errors"
	"io"
	"strconv"
	"strings"
)

func readArray(r *bufio.Reader) ([]string, error) {
	header, err := readLine(r)
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(header, "*") {
		return nil, errors.New("expected length at begin")
	}
	n, err := strconv.Atoi(header[1:])
	if err != nil {
		return nil, err
	}
	if n < 0 {
		return nil, errors.New("expected non-negative length")
	}

	var ret []string
	for range n {
		str, err := readBulkString(r)
		if err != nil {
			return nil, err
		}
		ret = append(ret, str)
	}
	return ret, nil
}

func readBulkString(r *bufio.Reader) (string, error) {
	header, err := readLine(r)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(header, "$") {
		return "", errors.New("expected header at begin")
	}

	n, err := strconv.Atoi(header[1:])
	if err != nil {
		return "", err
	}
	if n < 0 {
		return "", errors.New("expected non-negative length")
	}

	buf := make([]byte, n)
	_, err = io.ReadFull(r, buf)
	if err != nil {
		return "", err
	}

	str := string(buf)
	buf = make([]byte, 2)
	_, err = io.ReadFull(r, buf)
	if err != nil {
		return "", err
	}
	if string(buf) != "\r\n" {
		return "", errors.New("expected CRLF at end")
	}

	return str, nil
}

func readLine(r *bufio.Reader) (string, error) {
	str, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}
	if !strings.HasSuffix(str, "\r\n") {
		return "", errors.New("expected CRLF at end of line")
	}

	return str[:len(str)-2], nil
}
