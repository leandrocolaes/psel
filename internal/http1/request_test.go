package http1

import (
	"bufio"
	"bytes"
	"fmt"
	"net"
	"reflect"
	"strings"
	"testing"
)

func TestParseRequestGET(t *testing.T) {
	//happy way
	r := bufio.NewReader(strings.NewReader("GET /index.html HTTP/1.1\r\nHost: localhost:8080\r\n\r\n"))
	req, err := ParseRequest(r)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}

	esperado := &Request{Method: "GET", Target: "/index.html", Version: "HTTP/1.1", Headers: map[string]string{"host": "localhost:8080"}}
	if !reflect.DeepEqual(req, esperado) {
		t.Errorf("esperado %+v, veio %+v", esperado, req)
	}
}

func TestParseRequestBody(t *testing.T) {

	//now, only do is verifiy each result, but is very slowly manualy and simple
	body := "um texto simples\n"

	request := fmt.Sprintf("GET /index.html HTTP/1.1\r\nHost: localhost:8080\r\nContent-Length: %d\r\n\r\n%s", len(body), body)
	byteRequest := []byte(request)

	r := bufio.NewReader(bytes.NewReader(byteRequest))
	req, err := ParseRequest(r)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}

	contextlenght := fmt.Sprintf("%d", len(body))
	esperado := &Request{Method: "GET", Target: "/index.html", Version: "HTTP/1.1", Headers: map[string]string{"host": "localhost:8080", "content-length": "" + contextlenght}, Body: []byte(body)}
	if !reflect.DeepEqual(req, esperado) {
		t.Errorf("esperado %+v, veio %+v", esperado, req)
	}
}

// caso borda
func TestParseRequestHEADER(t *testing.T) {

	r := bufio.NewReader(strings.NewReader("GET /index.html HTTP/1.1\r\nX-Vazio:\r\nContent-Type: multipart/form-data\r\n\r\n"))
	req, err := ParseRequest(r)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}

	esperado := &Request{Method: "GET", Target: "/index.html", Version: "HTTP/1.1", Headers: map[string]string{"x-vazio": "", "content-type": "multipart/form-data"}}
	if !reflect.DeepEqual(req, esperado) {
		t.Errorf("esperado %+v, veio %+v", esperado, req)
	}

}

func TestParseFragmentado(t *testing.T) {
	client, server := net.Pipe()
	defer server.Close()

	esperado := &Request{Method: "GET", Target: "/index.html", Version: "HTTP/1.1", Headers: map[string]string{"host": "localhost:8080"}}

	go func() {
		defer client.Close()

		client.Write([]byte("GET /index."))
		client.Write([]byte("html HTTP/1.1\r\nHost: localhost"))
		client.Write([]byte(":8080\r\n\r\n"))

	}()

	r := bufio.NewReader(server) //não entendi porque adicionar o server dentro de certo, não é intuitivo
	req, err := ParseRequest(r)
	if err != nil {
		t.Fatalf("erro: %v", err) //porque a estrutura de um erro é asism? porque não é apenas um string? Qual a diferença entre .Fatal e .Fatalf
	}

	if !reflect.DeepEqual(req, esperado) {
		t.Errorf("esperado %+v veio %+v", esperado, req)
	}

}
