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

func saveFile(filename string, text string) {
	pathFile := fmt.Sprintf("../archive/%s.md", filename)
	err := os.WriteFile(pathFile, []byte(text), 0644)
	if err != nil {
		fmt.Printf("Erro ao escrever %v\n", err)
	}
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
	lines := strings.Split(Request, "\n")
	filename := strings.TrimSpace(lines[1])
	path := strings.TrimSpace(lines[0])
	textData := strings.Join(lines[2:], "\n")

	switch path {
	case "createFile":
		createFile(filename[:len(filename)-1])
	case "saveFile":
		saveFile(filename, textData)
		fmt.Printf("Resquest: %s", Request)
		fmt.Printf("Conteúdo escrito: %s", textData)
	}
}
