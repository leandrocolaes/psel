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

		if tamanho > 0 {
			buf := make([]byte, tamanho)

			_, err = io.ReadFull(r, buf)
			if err != nil {
				return nil, err
			}

			res.Body = buf
		} else {
			res.Body = nil
		}

	}

	return res, nil
}

func checkResponse(res *Response) (*Response, error) {
	if res == nil {
		return nil, fmt.Errorf("response vazio")
	}
	if res.Version == "" {
		return nil, fmt.Errorf("erro no version")
	}

	if res.StatusCode < 100 || res.StatusCode > 599 {
		return nil, fmt.Errorf("erro no statuscode")
	}

	content_length, ok := res.Headers["content-length"]
	if ok {
		length, err := strconv.Atoi(content_length)
		if err != nil {
			return nil, fmt.Errorf("erro ao converter header para int")
		}
		if length != len(res.Body) {
			res.Headers["content-length"] = strconv.Itoa(len(res.Body))
		}
	}
	if !ok {
		if res.Headers == nil {
			res.Headers = make(map[string]string)
		}
		if len(res.Body) > 0 {
			res.Headers["content-length"] = strconv.Itoa(len(res.Body))
		}
	}
	return res, nil
}

func (res *Response) Write(w io.Writer) error {
	res, err := checkResponse(res)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(w, "%s %d %s\r\n", res.Version, res.StatusCode, res.Reason)
	if err != nil {
		return err
	}

	for k, v := range res.Headers {
		_, err = fmt.Fprintf(w, "%s: %s\r\n", k, v)
		if err != nil {
			return err
		}
	}
	_, err = fmt.Fprintf(w, "\r\n")
	if err != nil {
		return err
	}

	_, err = w.Write(res.Body)
	if err != nil {
		return err
	}

	return nil
}
