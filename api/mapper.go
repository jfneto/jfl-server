package api

import (
	"jfl-server/api/dto"
	"jfl-server/domain"
)

func toEventoResponse(e domain.Evento) dto.EventoResponse {
	return dto.EventoResponse{
		ID:        e.ID,
		Conta:     e.Conta,
		Codigo:    e.Codigo,
		Descricao: e.Descricao,
		Particao:  e.Particao,
		Zona:      e.Zona,
		CriadoEm:  e.CriadoEm.Format("2006-01-02 15:04:05"),
	}
}
