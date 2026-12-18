package holidays

// EnglishName returns an English display label, falling back to the original
// name when a newly published event has no translation yet.
func (h Holiday) EnglishName() string {
	if name, ok := englishNames[h.Name]; ok {
		return name
	}
	return h.Name
}

var englishNames = map[string]string{
	"Confraternização Universal":                   "New Year's Day",
	"Carnaval":                                     "Carnival",
	"Quarta-Feira de Cinzas":                       "Ash Wednesday",
	"Paixão de Cristo":                             "Good Friday",
	"ponto facultativo":                            "Optional day off",
	"Tiradentes":                                   "Tiradentes Day",
	"Dia Mundial do Trabalho":                      "Labour Day",
	"Independência do Brasil":                      "Independence Day",
	"Nossa Senhora Aparecida":                      "Our Lady of Aparecida",
	"Dia do Servidor Público federal":              "Federal Civil Servants' Day",
	"Finados":                                      "All Souls' Day",
	"Proclamação da República":                     "Proclamation of the Republic",
	"Dia Nacional de Zumbi e da Consciência Negra": "National Zumbi and Black Consciousness Day",
	"Véspera do Natal":                             "Christmas Eve",
	"Natal":                                        "Christmas Day",
	"Véspera do Ano Novo":                          "New Year's Eve",
	"Revolução Constitucionalista":                 "Constitutionalist Revolution Day",
	"Independência da Bahia":                       "Bahia Independence Day",
	"1er janvier":                                  "New Year's Day",
	"Lundi de Pâques":                              "Easter Monday",
	"1er mai":                                      "Labour Day",
	"8 mai":                                        "Victory in Europe Day",
	"Ascension":                                    "Ascension Day",
	"Lundi de Pentecôte":                           "Whit Monday",
	"14 juillet":                                   "Bastille Day",
	"Assomption":                                   "Assumption of Mary",
	"Toussaint":                                    "All Saints' Day",
	"11 novembre":                                  "Armistice Day",
	"Jour de Noël":                                 "Christmas Day",
	"Ano Novo":                                     "New Year's Day",
	"Sexta-feira Santa":                            "Good Friday",
	"Domingo de Páscoa":                            "Easter Sunday",
	"Dia da Liberdade":                             "Freedom Day",
	"Dia do Trabalhador":                           "Labour Day",
	"Corpo de Deus":                                "Corpus Christi",
	"Dia de Portugal":                              "Portugal Day",
	"Assunção de Nossa Senhora":                    "Assumption of Mary",
	"Implantação da República":                     "Republic Day",
	"Dia de Todos os Santos":                       "All Saints' Day",
	"Restauração da Independência":                 "Restoration of Independence",
	"Imaculada Conceição":                          "Immaculate Conception",
	"Neujahr":                                      "New Year's Day",
	"Karfreitag":                                   "Good Friday",
	"Ostermontag":                                  "Easter Monday",
	"Tag der Arbeit":                               "Labour Day",
	"Christi Himmelfahrt":                          "Ascension Day",
	"Pfingstmontag":                                "Whit Monday",
	"Tag der Deutschen Einheit":                    "German Unity Day",
	"Erster Weihnachtstag":                         "Christmas Day",
	"Zweiter Weihnachtstag":                        "Second Day of Christmas",
}
