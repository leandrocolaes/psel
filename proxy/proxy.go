package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"strings"
)

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:8080")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	fmt.Println("Server is running")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal()
		}
		go reverseProxy(conn)
	}
}

func reverseProxy(conn net.Conn) {
	defer conn.Close()

	buf := make([]byte, 1<<19)
	n, err := conn.Read(buf)
	if err != nil {
		if err != io.EOF {
			log.Fatal()
		}
		return
	}

	// Entendendo como funciona a estrutura de um request
	// body := ""
	Request := string(buf[:n])
	method := strings.Fields(strings.Split(Request, "\n")[0])[0]
	path := strings.Fields(strings.Split(Request, "\n")[0])[1]
	body := strings.Split(Request, "\r\n\r\n")[1]
	if len(strings.Split(Request, "\n")) > 5 {
		//	body = strings.Split(Request, "\n")[4]
	}
	fmt.Printf("Method: %s, Path: %s \n", method, path)

	backendConn, err := net.Dial("tcp", "127.0.0.1:8081")
	if err != nil {
		log.Fatal()
	}
	postConn, err := net.Dial("tcp", "127.0.0.1:8082")
	if err != nil {
		log.Fatal()
	}

	// Gerenciando os requests
	var contentType string
	switch method {
	case "GET":
		// Tentando resolver o problema que o script.js do index.html do backendConn não eh lido direito
		switch path {
		case "/":
			contentType = "text/html"
		case "/script.js":
			contentType = "application/javascript"
		case "/style.css":
			contentType = "text/css"
		default:
			contentType = "text/plain"
		}
		fmt.Fprintf(backendConn, "%s\n", path)
		message, _ := io.ReadAll(backendConn) // le todo o conteudo da resposta e não apenas o headler

		header := fmt.Sprintf("HTTP/1.1 200 OK \r\nContent-Type: %s\r\nContent-Lengh: %d\r\n\r\n", contentType, len(message))

		conn.Write([]byte(header))
		conn.Write([]byte(message))
	case "POST":
		fmt.Fprintf(postConn, "%s\n %s\n", path, body) // enviando o nome do arquivo a ser criado para o postConn

		message, _ := io.ReadAll(backendConn)

		header := fmt.Sprintf("HTTP/1.1 200 OK \r\nContent-Type: %s\r\nContent-Lengh: %d\r\n\r\n", contentType, len(message))

		conn.Write([]byte(header))
		conn.Write([]byte(message))
	}
}
