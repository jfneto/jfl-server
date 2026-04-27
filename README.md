Aqui vai um **README.md pronto**, direto e útil — já alinhado com tudo que você construiu até agora.

---

# 🚨 JFL Alarm TCP Server (Go)

Servidor em Go para integração com centrais de alarme JFL via TCP, com parsing de eventos Contact ID, armazenamento em SQLite e API HTTP para consulta.

---

## 🧠 Arquitetura

```
Central JFL → TCP Server (Go)
                     ↓
                 Parser
                     ↓
                 SQLite
                     ↓
                 API HTTP
                     ↓
                 Frontend
```

---

## ⚙️ Funcionalidades

- ✅ Conexão TCP com central JFL
- ✅ Decodificação de eventos (Contact ID)
- ✅ Decode de status (keep alive)
- ✅ Persistência em SQLite
- ✅ API HTTP para consulta de eventos
- ✅ Filtros via query params
- ✅ Armazenamento de RAW data (debug/auditoria)

---

## 📁 Estrutura do projeto

```
jfl-server/
├── main.go
├── go.mod
├── db/
│   └── sqlite.go
├── tcp/
│   └── server.go
├── parser/
│   ├── event.go
│   └── status.go
├── decoder/
│   └── contactid.go
├── api/
│   └── server.go
```

---

## 🚀 Como rodar

### 1. Instalar dependências

```
go mod tidy
```

---

### 2. Executar

```
go run main.go
```

---

## 🌐 Portas

| Serviço       | Porta |
| ------------- | ----- |
| TCP (central) | 2034  |
| API HTTP      | 9001  |

---

## 📡 Integração com a central JFL

A central deve ser configurada para enviar eventos via TCP para:

```
IP do servidor
Porta: 2034
```

---

## 💾 Banco de dados

SQLite local:

```
./app.db
```

### Estrutura da tabela:

```sql
CREATE TABLE eventos (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    raw BLOB NOT NULL,
    conta TEXT,
    codigo TEXT,
    descricao TEXT,
    particao TEXT,
    zona TEXT,
    criado_em DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

---

## 🔍 API HTTP

### 📌 Listar eventos

```
GET /eventos
```

---

### 🔎 Query params disponíveis

| Parâmetro       | Tipo   | Descrição                            |
| --------------- | ------ | ------------------------------------ |
| limit           | int    | Limite de registros (default: 100)   |
| zona            | string | Filtra por zona                      |
| codigo          | string | Filtra por código Contact ID         |
| show_keep_alive | bool   | Inclui eventos 1602 (default: false) |

---

### 🧪 Exemplos

#### Últimos eventos

```
curl http://localhost:9001/eventos
```

---

#### Filtrar por zona

```
curl "http://localhost:9001/eventos?zona=021"
```

---

#### Mostrar keep alive

```
curl "http://localhost:9001/eventos?show_keep_alive=true"
```

---

## 🧠 Eventos suportados

Baseado no padrão Contact ID da JFL.

Exemplos:

| Código | Descrição                    |
| ------ | ---------------------------- |
| 1130   | Disparo de zona              |
| 3130   | Restauração                  |
| 1383   | Tamper                       |
| 1602   | Teste periódico (keep alive) |

---

## ⚠️ Observações importantes

- O servidor TCP deve ficar **sempre ativo**
- SQLite é suficiente para uso inicial
- Eventos `1602` são ocultados por padrão (ruído)
- RAW data é armazenado para auditoria e debug

---

## 🔌 Eletrificador

Integração via zona da central:

- Eletrificador → Zona da central
- Eventos chegam como Contact ID (ex: 1130)

---

## 🛠️ Próximos passos

- [ ] WebSocket (tempo real)
- [ ] Dashboard frontend
- [ ] Classificação de eventos (alarme / falha / sistema)
- [ ] Paginação avançada
- [ ] Deploy no Fly.io

---

## 🧨 Insight

Este projeto funciona como um **ingestor de eventos de segurança**, transformando dados brutos da central em uma API consumível.

---

## 📄 Licença

Uso pessoal / estudo.

---

Se quiser dar o próximo passo com impacto real:

👉 adiciona WebSocket + frontend simples
isso transforma esse projeto de “backend técnico” em **produto de verdade**.
