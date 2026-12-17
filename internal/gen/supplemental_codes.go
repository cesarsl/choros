package main

// tldOverrides overrides the default ".<lowercase-alpha2>" ccTLD for special cases.
var tldOverrides = map[string]string{
	"GB": ".uk",
	"XK": "", // No IANA ccTLD assigned yet
}

// fifaCodes maps ISO 3166-1 alpha-2 codes to FIFA 3-letter member association codes.
// Note: GB competes as constituent associations (ENG/SCO/WAL/NIR) so GB is omitted.
var fifaCodes = map[string]string{
	"AD": "AND", "AE": "UAE", "AF": "AFG", "AG": "ATG", "AI": "AIA", "AL": "ALB",
	"AM": "ARM", "AO": "ANG", "AR": "ARG", "AS": "ASA", "AT": "AUT", "AU": "AUS",
	"AW": "ARU", "AZ": "AZE", "BA": "BIH", "BB": "BRB", "BD": "BAN", "BE": "BEL",
	"BF": "BFA", "BG": "BUL", "BH": "BHR", "BI": "BDI", "BJ": "BEN", "BM": "BER",
	"BN": "BRU", "BO": "BOL", "BR": "BRA", "BS": "BAH", "BT": "BHU", "BW": "BOT",
	"BY": "BLR", "BZ": "BLZ", "CA": "CAN", "CD": "COD", "CF": "CTA", "CG": "CGO",
	"CH": "SUI", "CI": "CIV", "CK": "COK", "CL": "CHI", "CM": "CMR", "CN": "CHN",
	"CO": "COL", "CR": "CRC", "CU": "CUB", "CV": "CPV", "CW": "CUW", "CY": "CYP",
	"CZ": "CZE", "DE": "GER", "DJ": "DJI", "DK": "DEN", "DM": "DMA", "DO": "DOM",
	"DZ": "ALG", "EC": "ECU", "EE": "EST", "EG": "EGY", "ER": "ERI", "ES": "ESP",
	"ET": "ETH", "FI": "FIN", "FJ": "FIJ", "FO": "FRO", "FR": "FRA", "GA": "GAB",
	"GD": "GRN", "GE": "GEO", "GH": "GHA", "GI": "GIB", "GM": "GAM", "GN": "GUI",
	"GQ": "EQG", "GR": "GRE", "GT": "GUA", "GU": "GUM", "GW": "GNB", "GY": "GUY",
	"HK": "HKG", "HN": "HON", "HR": "CRO", "HT": "HAI", "HU": "HUN", "ID": "IDN",
	"IE": "IRL", "IL": "ISR", "IN": "IND", "IQ": "IRQ", "IR": "IRN", "IS": "ISL",
	"IT": "ITA", "JM": "JAM", "JO": "JOR", "JP": "JPN", "KE": "KEN", "KG": "KGZ",
	"KH": "CAM", "KM": "COM", "KN": "SKN", "KP": "PRK", "KR": "KOR", "KW": "KUW",
	"KY": "CAY", "KZ": "KAZ", "LA": "LAO", "LB": "LBN", "LC": "LCA", "LI": "LIE",
	"LK": "SRI", "LR": "LBR", "LS": "LES", "LT": "LTU", "LU": "LUX", "LV": "LVA",
	"LY": "LBY", "MA": "MAR", "MD": "MDA", "ME": "MNE", "MG": "MAD", "MK": "MKD",
	"ML": "MLI", "MM": "MYA", "MN": "MNG", "MO": "MAC", "MR": "MTN", "MS": "MSR",
	"MT": "MLT", "MU": "MRI", "MV": "MDV", "MW": "MWI", "MX": "MEX", "MY": "MAS",
	"MZ": "MOZ", "NA": "NAM", "NC": "NCL", "NE": "NIG", "NG": "NGA", "NI": "NCA",
	"NL": "NED", "NO": "NOR", "NP": "NEP", "NZ": "NZL", "OM": "OMA", "PA": "PAN",
	"PE": "PER", "PF": "TAH", "PG": "PNG", "PH": "PHI", "PK": "PAK", "PL": "POL",
	"PR": "PUR", "PS": "PLE", "PT": "POR", "PY": "PAR", "QA": "QAT", "RO": "ROU",
	"RS": "SRB", "RU": "RUS", "RW": "RWA", "SA": "KSA", "SB": "SOL", "SC": "SEY",
	"SD": "SDN", "SE": "SWE", "SG": "SGP", "SI": "SVN", "SK": "SVK", "SL": "SLE",
	"SM": "SMR", "SN": "SEN", "SO": "SOM", "SR": "SUR", "SS": "SSD", "ST": "STP",
	"SV": "SLV", "SY": "SYR", "SZ": "SWZ", "TC": "TCA", "TD": "CHA", "TG": "TOG",
	"TH": "THA", "TJ": "TJK", "TL": "TLS", "TM": "TKM", "TN": "TUN", "TO": "TGA",
	"TR": "TUR", "TT": "TRI", "TW": "TPE", "TZ": "TAN", "UA": "UKR", "UG": "UGA",
	"US": "USA", "UY": "URU", "UZ": "UZB", "VC": "VIN", "VE": "VEN", "VG": "VGB",
	"VI": "VIR", "VN": "VIE", "VU": "VAN", "WS": "SAM", "XK": "KVX", "YE": "YEM",
	"ZA": "RSA", "ZM": "ZAM", "ZW": "ZIM",
}

// vehicleCodes maps ISO 3166-1 alpha-2 codes to UN/Vienna Convention international
// vehicle registration (oval sticker) codes.
var vehicleCodes = map[string]string{
	"AD": "AND", "AE": "UAE", "AF": "AFG", "AG": "AG", "AL": "AL", "AM": "AM",
	"AO": "AO", "AR": "RA", "AT": "A", "AU": "AUS", "AZ": "AZ", "BA": "BIH",
	"BB": "BDS", "BD": "BD", "BE": "B", "BF": "BF", "BG": "BG", "BH": "BRN",
	"BI": "RU", "BJ": "DY", "BN": "BRU", "BO": "BOL", "BR": "BR", "BS": "BS",
	"BW": "BW", "BY": "BY", "BZ": "BZ", "CA": "CDN", "CD": "CGO", "CF": "RCA",
	"CG": "RCB", "CH": "CH", "CI": "CI", "CL": "RCH", "CM": "CAM", "CN": "CHN",
	"CO": "CO", "CR": "CR", "CU": "C", "CV": "CV", "CY": "CY", "CZ": "CZ",
	"DE": "D", "DJ": "DJI", "DK": "DK", "DM": "WD", "DO": "DOM", "DZ": "DZ",
	"EC": "EC", "EE": "EST", "EG": "ET", "ER": "ER", "ES": "E", "ET": "ETH",
	"FI": "FIN", "FJ": "FJI", "FO": "FO", "FR": "F", "GA": "G", "GB": "UK",
	"GD": "WG", "GE": "GE", "GH": "GH", "GI": "GBZ", "GM": "WAG", "GN": "RG",
	"GQ": "GQ", "GR": "GR", "GT": "GCA", "GW": "GNB", "GY": "GUY", "HK": "HK",
	"HN": "HN", "HR": "HR", "HT": "RH", "HU": "H", "ID": "RI", "IE": "IRL",
	"IL": "IL", "IM": "GBM", "IN": "IND", "IQ": "IRQ", "IR": "IR", "IS": "IS",
	"IT": "I", "JE": "GBJ", "JM": "JA", "JO": "HKJ", "JP": "J", "KE": "EAK",
	"KG": "KG", "KH": "KH", "KM": "COM", "KN": "KN", "KP": "KP", "KR": "ROK",
	"KW": "KWT", "KZ": "KZ", "LA": "LAO", "LB": "RL", "LC": "WL", "LI": "FL",
	"LK": "CL", "LR": "LB", "LS": "LS", "LT": "LT", "LU": "L", "LV": "LV",
	"LY": "LAR", "MA": "MA", "MC": "MC", "MD": "MD", "ME": "MNE", "MG": "RM",
	"MK": "NMK", "ML": "RMM", "MM": "MYA", "MN": "MGL", "MO": "MO", "MR": "RIM",
	"MT": "M", "MU": "MS", "MV": "MV", "MW": "MW", "MX": "MEX", "MY": "MAL",
	"MZ": "MOC", "NA": "NAM", "NE": "RN", "NG": "WAN", "NI": "NIC", "NL": "NL",
	"NO": "N", "NP": "NEP", "NZ": "NZ", "OM": "OM", "PA": "PA", "PE": "PE",
	"PG": "PNG", "PH": "RP", "PK": "PK", "PL": "PL", "PS": "PS", "PT": "P",
	"PY": "PY", "QA": "Q", "RO": "RO", "RS": "SRB", "RU": "RUS", "RW": "RWA",
	"SA": "KSA", "SC": "SY", "SD": "SUD", "SE": "S", "SG": "SGP", "SI": "SLO",
	"SK": "SK", "SL": "WAL", "SM": "RSM", "SN": "SN", "SO": "SO", "SR": "SME",
	"ST": "STP", "SV": "ES", "SY": "SYR", "SZ": "SD", "TD": "TCH", "TG": "TG",
	"TH": "T", "TJ": "TJ", "TM": "TM", "TN": "TN", "TO": "TO", "TR": "TR",
	"TT": "TT", "TW": "RC", "TZ": "EAT", "UA": "UA", "UG": "EAU", "US": "USA",
	"UY": "ROU", "UZ": "UZ", "VA": "V", "VC": "WV", "VE": "YV", "VN": "VN",
	"WS": "WS", "XK": "RKS", "YE": "YAR", "ZA": "ZA", "ZM": "Z", "ZW": "ZW",
}
