package dto

type EventoResponse struct {
	ID        int    `json:"id"`
	Conta     string `json:"conta"`
	Codigo    string `json:"codigo"`
	Descricao string `json:"descricao"`
	Particao  string `json:"particao"`
	Zona      string `json:"zona"`
	CriadoEm  string `json:"criado_em"`
}
