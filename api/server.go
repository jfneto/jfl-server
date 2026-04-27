package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"jfl-server/api/dto"
	"jfl-server/db"
	"jfl-server/domain"
)

func StartAPI(port int) {
	http.HandleFunc("/eventos", getEventos)

	addr := fmt.Sprintf(":%d", port)
	log.Println("API HTTP rodando na porta", addr)

	log.Fatal(http.ListenAndServe(addr, nil))
}

func getEventos(w http.ResponseWriter, r *http.Request) {

	q := r.URL.Query()

	limit := 100
	if l := q.Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil {
			limit = parsed
		}
	}

	query := `
		SELECT id, conta, codigo, descricao, particao, zona, criado_em
		FROM eventos
		WHERE 1=1
	`

	args := []any{}

	zona := q.Get("zona")
	codigo := q.Get("codigo")

	if zona != "" {
		query += " AND zona = ?"
		args = append(args, zona)
	}

	if codigo != "" {
		query += " AND codigo = ?"
		args = append(args, codigo)
	}

	showKeepAlive := false

	if v := r.URL.Query().Get("show_keep_alive"); v != "" {
		if parsed, err := strconv.ParseBool(v); err == nil {
			showKeepAlive = parsed
		}
	}

	if !showKeepAlive {
		query += " AND codigo != ?"
		args = append(args, "1602")
	}

	query += " ORDER BY id DESC LIMIT ?"
	args = append(args, limit)

	rows, err := db.DB.Query(query, args...)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	var eventos []dto.EventoResponse

	for rows.Next() {
		var e domain.Evento
		rows.Scan(&e.ID, &e.Conta, &e.Codigo, &e.Descricao, &e.Particao, &e.Zona, &e.CriadoEm)

		eventos = append(eventos, toEventoResponse(e))
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(eventos)
}
