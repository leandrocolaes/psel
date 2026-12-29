package http1

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Request struct {
	Method  string
	Target  string
	Version string
	Headers map[string]string
	Body    []byte
}

func checkRequest(req *Request) (*Request, error) {
	if req == nil {
		return nil, fmt.Errorf("struct vazia")
	}

	if req.Method == "" {
		return nil, fmt.Errorf("falta method")
	}

	if req.Target == "" {
		return nil, fmt.Errorf("falta target")
		// Talvez um tratamento de erro mandando para um site padrão ou site default para erro
	}

	if req.Version == "" {
		return nil, fmt.Errorf("falta version")
	}

	if len(req.Body) > 0 {
		if req.Headers == nil {
			req.Headers = make(map[string]string)
		}
		if req.Headers["content-length"] != strconv.Itoa(len(req.Body)) {
			req.Headers["content-length"] = strconv.Itoa(len(req.Body))
			return req, nil
		}
	}

	return req, nil
}

func ParseRequest(r *bufio.Reader) (*Request, error) {
	req := &Request{
		Headers: make(map[string]string),
	}
	//cannot transform the bufio.reader in string, i willl try my best
	request, err := r.ReadString('\n') //dont have a way to transform this in a func?
	if err != nil {
		return nil, err
	}
	line := strings.ReplaceAll(request, "\r\n", "")
	startline := strings.Fields(line)

	if len(startline) != 3 {
		return nil, fmt.Errorf("start line invalida: %q", line)
	}

	method := startline[0]
	target := startline[1]
	version := startline[2]

	req.Method = method
	req.Target = target
	req.Version = version

	request, err = r.ReadString('\n')
	if err != nil {
		return nil, err
	}

	for request != "\r\n" {
		headerName, headerContent, ok := strings.Cut(request, ":")
		if !ok {
			return nil, fmt.Errorf("não pude cortar corretamente o header: %q", request)
		}

		headerContent = strings.TrimSpace(headerContent)
		req.Headers[strings.ToLower(headerName)] = headerContent

		request, err = r.ReadString('\n')
		if err != nil {
			return nil, err
		}
	}

	lenght, ok := req.Headers["content-length"]

	if ok {
		tamanho, err := strconv.Atoi(lenght)
		if err != nil {
			return nil, err
		}
		if tamanho < 0 {
			return nil, fmt.Errorf("Tamanho menor que 0")
		}

		buf := make([]byte, tamanho)
		_, err = io.ReadFull(r, buf)
		if err != nil {
			return nil, err
		}

		req.Body = buf
	}

	return req, nil
}

func (req *Request) Write(w io.Writer) error { //o que é um io.Writer?
	//verificando a integridade do req
	req, err := checkRequest(req)
	if err != nil {
		return err
		//será q o correto deverá ser enviado um nil e não um err?
	}

	//escrevendo no w
	if _, err := fmt.Fprintf(w, "%s %s %s\r\n", req.Method, req.Target, req.Version); err != nil {
		return err
	}
	for k, v := range req.Headers {
		if _, err := fmt.Fprintf(w, "%s: %s\r\n", k, v); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "\r\n"); err != nil {
		return err
	}
	if len(req.Body) > 0 {
		if _, err := w.Write(req.Body); err != nil {
			return err
		}
	}

	return nil
}
