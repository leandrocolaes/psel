package http1

import (
	"bufio"
	"bytes"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestResponseHappyWay(t *testing.T) { // porque é testing.T e não .B?
	response := "HTTP/1.1 200 OK\r\n" +
		"Content-Type: text/plain\r\n" +
		"Server: go-server/1.0\r\n" +
		"Content-Length: 11\r\n" +
		"\r\n" +
		"hello world"

	esperado := &Response{
		Version:    "HTTP/1.1",
		StatusCode: 200,
		Reason:     "OK",
		Headers:    map[string]string{"content-type": "text/plain", "server": "go-server/1.0", "content-length": "11"},
		Body:       []byte("hello world"),
	}

	r := bufio.NewReader(strings.NewReader(response)) //ainda não entendi esse ainda
	obtido, err := ParseResponse(r)
	if err != nil {
		t.Fatalf("Não conseguiu fazer o ParseResponse corretamente: %v", err)
	}

	if !reflect.DeepEqual(obtido, esperado) {
		t.Errorf("Não foi obtido o mesmo. obtido: %+v, esperado:%+v", obtido, esperado)
	}
}

// Testa se o SPlitN está correto
func TestResponseStartLine(t *testing.T) {
	response := "HTTP/1.1 500 Internal Server Error\r\n" +
		"Content-Type: text/plain\r\n" +
		"Server: go-server/1.0\r\n" +
		"Connection: close\r\n" +
		"Content-Length: 20\r\n" +
		"\r\n" +
		"something went wrong"

	esperado := &Response{
		Version:    "HTTP/1.1",
		StatusCode: 500,
		Reason:     "Internal Server Error",
		Headers:    map[string]string{"content-type": "text/plain", "server": "go-server/1.0", "connection": "close", "content-length": "20"},
		Body:       []byte("something went wrong"),
	}

	r := bufio.NewReader(strings.NewReader(response))
	obtido, err := ParseResponse(r)
	if err != nil {
		t.Errorf("Não conseguir fazer o ParseResponse: %v", err)
	}

	if !reflect.DeepEqual(obtido, esperado) {
		t.Errorf("Não foi obtido o mesmo. obtido: %+v, esperado: %+v", obtido, esperado)
	}
}

func TestResponseStatusCodeWrong(t *testing.T) {
	response := "HTTP/1.1 abc Created\r\n" +
		"Content-Type: application/json\r\n" +
		"Location: http://localhost:8080/api/items/42\r\n" +
		"Cache-Control: no-cache\r\n" +
		"Content-Length: 24\r\n" +
		"\r\n" +
		`{"id":42,"created":true}`

	r := bufio.NewReader(strings.NewReader(response))
	obtido, err := ParseResponse(r)
	if err == nil {
		t.Errorf("Deveria ocorrer um erro com o StatusCode")
	}

	if obtido != nil {
		t.Errorf("Vazou uma struct não nill: %+v", obtido) //o que é esse +v
	}
}

func TestResponseWriteHappyWay(t *testing.T) {
	response := "HTTP/1.1 401 Unauthorized\r\n" +
		"Content-Type: application/json\r\n" +
		"WWW-Authenticate: Bearer realm=\"api\"\r\n" +
		"Server: go-server/1.0\r\n" +
		"Content-Length: 25\r\n" +
		"\r\n" +
		`{"error":"invalid token"}`
	var buf bytes.Buffer

	r := bufio.NewReader(strings.NewReader(response))
	esperado, err := ParseResponse(r)
	if err != nil {
		t.Fatalf("Erro ao fazer o ParseResponse %v", err)
	}

	err = esperado.Write(&buf)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}

	r = bufio.NewReader(strings.NewReader(buf.String()))
	obtido, err := ParseResponse(r)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}

	if !reflect.DeepEqual(obtido, esperado) {
		t.Errorf("Resposta diferente. obtido: %v. esperado: %v", obtido, esperado)
	}
}

func TestResponseWriteContentLenght(t *testing.T) {
	response := &Response{
		Version:    "HTTP/1.1",
		StatusCode: 200,
		Reason:     "OK",
		Headers:    nil,
		Body:       []byte("hello without headers"),
	}

	esperado := &Response{
		Version:    "HTTP/1.1",
		StatusCode: 200,
		Reason:     "OK",
		Headers:    map[string]string{"content-length": "" + strconv.Itoa(len([]byte("hello without headers")))}, // use nil if your parser doesn't call make(map[string]string)
		Body:       []byte("hello without headers"),
	}

	var buf bytes.Buffer

	err := response.Write(&buf)
	if err != nil {
		t.Errorf("erro: %v", err)
	}

	r := bufio.NewReader(strings.NewReader(buf.String()))
	obtido, err := ParseResponse(r)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}

	if !reflect.DeepEqual(obtido, esperado) {
		t.Errorf("não teve resultado igual. obtido %#v, esperado %#v", obtido, esperado)
	}

}

func TestResponseWriteBodyNotEqualHeader(t *testing.T) {
	response := &Response{
		Version:    "HTTP/1.1",
		StatusCode: 200,
		Reason:     "OK",
		Headers:    map[string]string{"content-length": "10"},
		Body:       nil,
	}

	var buf bytes.Buffer

	err := response.Write(&buf)
	if err != nil {
		t.Fatalf("erro %v", err)
	}

	r := bufio.NewReader(strings.NewReader(buf.String()))
	obtido, err := ParseResponse(r)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}

	esperado := &Response{
		Version:    "HTTP/1.1",
		StatusCode: 200,
		Reason:     "OK",
		Headers:    map[string]string{"content-length": "0"},
		Body:       nil,
	}

	if !reflect.DeepEqual(obtido, esperado) {
		t.Errorf("não teve o resultado esperado. obtido: %#v esperado: %#v", obtido, esperado)
	}

}
