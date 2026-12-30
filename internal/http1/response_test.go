package http1

import (
	"bufio"
	"reflect"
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
