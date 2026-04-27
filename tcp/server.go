package tcp

import (
	"encoding/hex"
	"fmt"
	"log"
	"net"

	"jfl-server/parser"
)

func StartServer(port int) {
	listener, err := net.Listen("tcp", ":"+itoa(port))
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Servidor TCP escutando na porta", port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Erro ao aceitar conexão:", err)
			continue
		}

		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	addr := conn.RemoteAddr().String()
	log.Println("Nova conexão:", addr)

	buffer := make([]byte, 1024)

	for {
		n, err := conn.Read(buffer)
		if err != nil {
			log.Println("Conexão encerrada:", addr)
			return
		}

		data := buffer[:n]

		log.Println("RAW HEX:", hex.EncodeToString(data))

		response := parser.HandleMessage(data)

		if response != nil {
			conn.Write(response)
		}
	}
}

// helper simples (evita strconv por agora)
func itoa(i int) string {
	return fmt.Sprintf("%d", i)
}
