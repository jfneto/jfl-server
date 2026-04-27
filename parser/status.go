package parser

import "fmt"

type Status struct {
	SireneA bool
	SireneB bool
	SireneC bool
	SireneD bool

	IP            string
	SIM           string
	Conectividade string
}

type Status2 struct {
	PartAArmada bool
	PartBArmada bool
	PartCArmada bool
	PartDArmada bool
	Problema    bool
}

func DecodeStatus(b byte) Status {

	return Status{
		SireneA: (b & (1 << 0)) != 0,
		SireneB: (b & (1 << 1)) != 0,
		SireneC: (b & (1 << 2)) != 0,
		SireneD: (b & (1 << 3)) != 0,

		IP: map[bool]string{
			false: "IP1",
			true:  "IP2",
		}[(b&(1<<4)) != 0],

		SIM: map[bool]string{
			false: "SIM1",
			true:  "SIM2",
		}[(b&(1<<5)) != 0],

		Conectividade: map[bool]string{
			false: "Ethernet",
			true:  "GPRS",
		}[(b&(1<<6)) != 0],
	}
}

func DecodeStatus2(b byte) Status2 {
	return Status2{
		PartAArmada: (b & (1 << 0)) != 0,
		PartBArmada: (b & (1 << 1)) != 0,
		PartCArmada: (b & (1 << 2)) != 0,
		PartDArmada: (b & (1 << 3)) != 0,
		Problema:    (b & (1 << 4)) != 0,
	}
}

func parseKeepAliveResponse(data []byte) {

	if len(data) < 9 {
		return
	}

	if data[0] != 0x93 {
		return
	}

	status1 := DecodeStatus(data[1])
	sinal := data[2]
	part := data[3]
	status2 := DecodeStatus2(data[4])

	fmt.Println("==== STATUS DA CENTRAL ====")

	fmt.Println("Conectividade:", status1.Conectividade)
	fmt.Println("IP:", status1.IP)
	fmt.Println("SIM:", status1.SIM)

	fmt.Println("Sinal:", sinal)
	fmt.Println("Partição ativa:", part)

	fmt.Println("Partições armadas:")
	fmt.Println("  A:", status2.PartAArmada)
	fmt.Println("  B:", status2.PartBArmada)
	fmt.Println("  C:", status2.PartCArmada)
	fmt.Println("  D:", status2.PartDArmada)

	fmt.Println("Problema ativo:", status2.Problema)

	fmt.Println("===========================")
}
