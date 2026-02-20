package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strings"
)

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:8081")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	fmt.Println("Backend is running")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal()
		}

		go handleConn(conn)
	}
}

func handleConn(conn net.Conn) {
	defer conn.Close()

	buf := make([]byte, 1<<19) // leitura
	n, err := conn.Read(buf)
	if err != nil {
		if err != io.EOF {
			log.Fatal()
		}
		return
	}

	Request := string(buf[:n])
	path := strings.Fields(strings.Split(Request, "\n")[0])[0]
	fmt.Printf("path: %s \n", path)

	var filename string
	switch path {
	case "/":
		filename = "../files/index.html"
	case "/script.js":
		filename = "../files/script.js"
	case "/archive/homepage.md":
		filename = "../archive/homepage.md"
	case "/style.css":
		filename = "../files/style.css"
	default:
		filename = "../" + path
	}
	bodyBytes, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println("Arquivo não lido")
		log.Fatal(err)
	}

	conn.Write(bodyBytes)
}
