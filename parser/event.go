package parser

import (
	"fmt"
	"log"

	"jfl-server/db"
	"jfl-server/decoder"
)

func HandleMessage(data []byte) []byte {

	if len(data) == 0 {
		return nil
	}

	switch data[0] {

	case '!':
		log.Println("Handshake recebido")
		return []byte("+")

	case '@':
		log.Println("KeepAlive recebido")
		// responde keep (3 min)
		response := []byte{0x40, 0x03}
		return response

	// evento recebido na sequencia do keep alive
	case 0x93:
		parseKeepAliveResponse(data)
		return nil

	case '$':
		parseEvent(data)
		return []byte{0x40, 0x03}

	default:
		log.Println("Tipo desconhecido:", data[0])
		return nil
	}
}

func parseEvent(data []byte) {
	if len(data) < 16 {
		log.Println("Evento inválido")
		return
	}

	conta := string(data[1:5])
	evento := string(data[5:9])
	particao := string(data[9:11])
	zona := string(data[11:14])
	contador := data[14]
	status := data[15]

	decoded := decoder.DecodeContactID(evento)
	statusDecoded := DecodeStatus(status)

	fmt.Println("==== EVENTO ====")
	fmt.Println("Conta:", conta)
	fmt.Println("Código:", decoded.Codigo)
	fmt.Println("Descrição:", decoded.Descricao)
	fmt.Println("Tipo:", decoded.Tipo)
	fmt.Println("Partição:", particao)
	fmt.Println("Zona:", zona)
	fmt.Printf("Contador: %X\n", contador)
	fmt.Println("Status:")
	fmt.Println("  Sirene A:", statusDecoded.SireneA)
	fmt.Println("  Sirene B:", statusDecoded.SireneB)
	fmt.Println("  Sirene C:", statusDecoded.SireneC)
	fmt.Println("  Sirene D:", statusDecoded.SireneD)
	fmt.Println("  IP:", statusDecoded.IP)
	fmt.Println("  SIM:", statusDecoded.SIM)
	fmt.Println("  Conectividade:", statusDecoded.Conectividade)
	fmt.Println("================")

	db.SalvarEvento(data, conta, decoded.Codigo, decoded.Descricao, particao, zona)

	if decoded.Descricao == "Desconhecido" {
		log.Println("⚠️ Evento não mapeado:", evento)
	}

}
