package db

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() {
	var err error

	// LOCAL (depois no Fly vira /data/app.db)
	DB, err = sql.Open("sqlite3", "./app.db")
	if err != nil {
		log.Fatal(err)
	}

	createTable()
}

func createTable() {
	query := `
	CREATE TABLE IF NOT EXISTS eventos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,

		-- RAW (fonte da verdade)
		raw BLOB NOT NULL,

		-- dados parseados
		conta TEXT,
		codigo TEXT,
		descricao TEXT,
		particao TEXT,
		zona TEXT,

		-- metadados
		criado_em DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err := DB.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
}

func SalvarEvento(raw []byte, conta, codigo, descricao, particao, zona string) {
	_, err := DB.Exec(`
		INSERT INTO eventos (raw, conta, codigo, descricao, particao, zona)
		VALUES (?, ?, ?, ?, ?, ?)
	`, raw, conta, codigo, descricao, particao, zona)

	if err != nil {
		log.Println("Erro ao salvar:", err)
	}
}
