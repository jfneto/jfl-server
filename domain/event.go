package domain

import "time"

type Evento struct {
	ID        int
	Conta     string
	Codigo    string
	Descricao string
	Particao  string
	Zona      string
	CriadoEm  time.Time
}
