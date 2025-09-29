package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

func main() {
	// This is a placeholder main function.
	// The actual implementation would go here.
	listener, err := net.Listen("tcp", ":9000")
	if err != nil {
		panic(err)
	}
	defer listener.Close()

	fmt.Println("Server is listening on port 9000")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error: ", err)
			continue
		}

		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	clientAddr := conn.RemoteAddr().String()
	fmt.Printf("Nuevo cliente conectado: %s \n", clientAddr)

	conn.Write([]byte("Conexión establecida. Escribe 'exit' para salir. \n"))

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		text := scanner.Text()
		fmt.Printf("[%s] %s \n", clientAddr, text)

		if strings.TrimSpace(text) == "exit" {
			fmt.Fprintf(conn, "Good bye, %s \n", clientAddr)
			break
		}

		response := fmt.Sprintf("Eco: %s \n", text)
		conn.Write([]byte(response))
	}

	fmt.Printf("Client disconnected: %s \n", clientAddr)
}
