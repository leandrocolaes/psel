package http1

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Response struct {
	Version    string
	StatusCode int
	Reason     string
	Headers    map[string]string
	Body       []byte
}

func ParseResponse(r *bufio.Reader) (*Response, error) {
	res := &Response{
		Headers: make(map[string]string),
	}

	response, err := r.ReadString('\n')
	if err != nil {
		return nil, err
	}

	line := strings.ReplaceAll(response, "\r\n", "")
	parts := strings.SplitN(line, " ", 3)
	if len(parts) < 3 {
		return nil, fmt.Errorf("não possui ' ' o suficiente")
	}

	if parts[0] == "" || parts[1] == "" {
		return nil, fmt.Errorf("startline sem os itens: %s", line)
	}

	res.Version = parts[0]
	res.StatusCode, err = strconv.Atoi(parts[1])
	if err != nil {
		return nil, err
	}
	if 100 > res.StatusCode || res.StatusCode > 599 {
		return nil, fmt.Errorf("StatusCode fora do range")
	}
	res.Reason = parts[2]

	response, err = r.ReadString('\n')
	if err != nil {
		return nil, err
	}

	for response != "\r\n" {
		headerName, headerContent, ok := strings.Cut(response, ":")
		if !ok {
			return nil, fmt.Errorf("não pude cortar corretamente o header: %q", response)
		}

		headerContent = strings.TrimSpace(headerContent)
		res.Headers[strings.ToLower(headerName)] = headerContent

		response, err = r.ReadString('\n')
		if err != nil {
			return nil, err
		}
	}

	lenght, ok := res.Headers["content-length"]

	if ok {
		tamanho, err := strconv.Atoi(lenght)
		if err != nil {
			return nil, err
		}
		if tamanho < 0 {
			return nil, fmt.Errorf("tamanho menor que 0")
		}

		buf := make([]byte, tamanho)
		_, err = io.ReadFull(r, buf)
		if err != nil {
			return nil, err
		}

		res.Body = buf
	}

	return res, nil
}
