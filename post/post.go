package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"os"
)

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:8082")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	fmt.Println("PostServer is running")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal()
		}
		go handleConn(conn)
	}
}

func createFile(filename string) {
	path := fmt.Sprintf("../archive/%s.md", filename)
	file, err := os.Create(path)
	if err != nil {
		fmt.Printf("Erro ao criar o arquivo: %v\n", err)
	}

	defer file.Close()
}

func handleConn(conn net.Conn) {
	defer conn.Close()

	buf := make([]byte, 1<<19)
	n, err := conn.Read(buf)
	if err != nil {
		if err != io.EOF {
			log.Fatal()
		}
		return
	}

	Request := string(buf[:n])
	createFile(Request[:len(Request)-1])

	fmt.Printf("Resquest: %s", Request)
}
