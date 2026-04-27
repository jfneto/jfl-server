package decoder

type ContactID struct {
	Tipo      string
	Codigo    string
	Descricao string
}

var eventos = map[string]string{

	// 🚨 Alarmes
	"1100": "Emergência Médica",
	"1110": "Incêndio",
	"1120": "Pânico",
	"1121": "Coação",
	"1122": "Pânico silencioso",
	"1130": "Disparo da zona",
	"1134": "Alarme de porta aberta",
	"1137": "Alarme de zona tipo tamper",

	// ⚠️ Problemas
	"1300": "Problema da saída auxiliar",
	"1301": "Falta de AC",
	"1302": "Problema da bateria da central",
	"1306": "Alteração de programação",
	"1311": "Bateria morta",
	"1321": "Problema de sirene",
	"1322": "Problema de supervisão da sirene Bus",
	"1330": "Problema de teclado",
	"1333": "Problema de supervisão PGM Bus",
	"1338": "Bateria fraca de controle remoto",
	"1342": "Problema de AC do teclado sem fio",
	"1345": "Bateria fraca do teclado sem fio",
	"1351": "Problema de linha telefônica",
	"1360": "Problema de GPRS",
	"1361": "Problema de Ethernet",
	"1362": "Problema de SMS",
	"1363": "Problema de módulo celular",
	"1364": "Problema de SIM card",
	"1366": "Problema de módulo Ethernet",
	"1369": "Problema cabo de rede",
	"1370": "Curto de zona",
	"1381": "Problema de supervisão do sensor",
	"1383": "Problema de tamper do sensor",
	"1384": "Bateria fraca de sensores sem fio",
	"1391": "Problema de supervisão do pânico",

	// 🔐 Acesso / usuário
	"1410": "Acesso remoto à programação",
	"1421": "Acesso negado (senha errada)",
	"1422": "PGM acionada pelo usuário",

	// 🚶 Ronda
	"1429": "Início de ronda",
	"1430": "Fim de ronda",
	"1611": "Ronda OK",
	"1612": "Falha na ronda",

	// ⚙️ Sistema
	"1570": "Zona inibida (bypass)",
	"1573": "Zona autoanulada",
	"1602": "Teste periódico",
	"1627": "Entrou na programação",
	"1628": "Saiu da programação",

	// 🔒 Arme
	"1401": "Desarme",
	"1403": "Auto desarme por horário",
	"1407": "Desarme remoto",
	"1409": "Desarme por controle remoto",
}

var restauracoes = map[string]string{

	// 🚨 Alarmes
	"3130": "Restauração do disparo da zona",
	"3134": "Restauração do alarme de porta aberta",
	"3137": "Restauração de tamper",

	// ⚠️ Problemas
	"3300": "Restauração saída auxiliar",
	"3301": "Restauração AC",
	"3302": "Restauração bateria da central",
	"3321": "Restauração sirene",
	"3322": "Restauração supervisão sirene Bus",
	"3330": "Restauração teclado",
	"3333": "Restauração supervisão PGM Bus",
	"3338": "Restauração bateria controle remoto",
	"3342": "Restauração AC teclado sem fio",
	"3345": "Restauração bateria teclado sem fio",
	"3351": "Restauração linha telefônica",
	"3360": "Restauração GPRS",
	"3361": "Restauração Ethernet",
	"3362": "Restauração SMS",
	"3363": "Restauração módulo celular",
	"3364": "Restauração SIM card",
	"3366": "Restauração módulo Ethernet",
	"3369": "Restauração cabo de rede",
	"3370": "Restauração curto de zona",
	"3381": "Restauração supervisão sensor",
	"3383": "Restauração tamper sensor",
	"3384": "Restauração bateria sensores",
	"3391": "Restauração supervisão pânico",

	// 🔐 Usuário
	"3422": "PGM desacionada pelo usuário",

	//  🔒 Arme
	"3401": "Arme",
	"3403": "Autoarme por horário",
	"3404": "Autoarme por inatividade",
	"3407": "Arme remoto",
	"3408": "Arme rápido",
	"3409": "Arme por controle remoto",
	"3441": "Arme STAY",
	"3464": "Autoarme adiado",
}

func DecodeContactID(code string) ContactID {

	if desc, ok := eventos[code]; ok {
		return ContactID{
			Tipo:      "Evento",
			Codigo:    code,
			Descricao: desc,
		}
	}

	if desc, ok := restauracoes[code]; ok {
		return ContactID{
			Tipo:      "Restauração",
			Codigo:    code,
			Descricao: desc,
		}
	}

	return ContactID{
		Tipo:      "Desconhecido",
		Codigo:    code,
		Descricao: "Não mapeado",
	}
}
