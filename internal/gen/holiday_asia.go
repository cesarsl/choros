package main

import "fmt"

// Indonesia publishes national holidays and collective leave by annual decree.
// Religious dates and collective leave are included only for published years.
func indonesia(year int) []event {
	var national, leave []event
	switch year {
	case 2026:
		national = []event{
			{"01-01", "", "National", "Tahun Baru 2026 Masehi", "", "ID-2026", false, "Confirmed"},
			{"01-16", "", "National", "Isra Mikraj Nabi Muhammad S.A.W.", "", "ID-2026", false, "Confirmed"},
			{"02-17", "", "National", "Tahun Baru Imlek 2577 Kongzili", "", "ID-2026", false, "Confirmed"},
			{"03-19", "", "National", "Hari Suci Nyepi (Tahun Baru Saka 1948)", "", "ID-2026", false, "Confirmed"},
			{"03-21", "", "National", "Idul Fitri 1447 Hijriah", "", "ID-2026", false, "Confirmed"},
			{"03-22", "", "National", "Idul Fitri 1447 Hijriah", "", "ID-2026", false, "Confirmed"},
			{"04-03", "", "National", "Wafat Yesus Kristus", "", "ID-2026", false, "Confirmed"},
			{"04-05", "", "National", "Kebangkitan Yesus Kristus (Paskah)", "", "ID-2026", false, "Confirmed"},
			{"05-01", "", "National", "Hari Buruh Internasional", "", "ID-2026", false, "Confirmed"},
			{"05-14", "", "National", "Kenaikan Yesus Kristus", "", "ID-2026", false, "Confirmed"},
			{"05-27", "", "National", "Idul Adha 1447 Hijriah", "", "ID-2026", false, "Confirmed"},
			{"05-31", "", "National", "Hari Raya Waisak 2570 BE", "", "ID-2026", false, "Confirmed"},
			{"06-01", "", "National", "Hari Lahir Pancasila", "", "ID-2026", false, "Confirmed"},
			{"06-16", "", "National", "1 Muharam Tahun Baru Islam 1448 Hijriah", "", "ID-2026", false, "Confirmed"},
			{"08-17", "", "National", "Proklamasi Kemerdekaan", "", "ID-2026", false, "Confirmed"},
			{"08-25", "", "National", "Maulid Nabi Muhammad S.A.W.", "", "ID-2026", false, "Confirmed"},
			{"12-25", "", "National", "Kelahiran Yesus Kristus", "", "ID-2026", false, "Confirmed"},
		}
		leave = []event{
			{"02-16", "", "Optional", "Cuti Bersama Tahun Baru Imlek 2577 Kongzili", "Collective leave under the 2026 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2026", false, "Confirmed"},
			{"03-18", "", "Optional", "Cuti Bersama Hari Suci Nyepi (Tahun Baru Saka 1948)", "Collective leave under the 2026 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2026", false, "Confirmed"},
			{"03-20", "", "Optional", "Cuti Bersama Idul Fitri 1447 Hijriah", "Collective leave under the 2026 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2026", false, "Confirmed"},
			{"03-23", "", "Optional", "Cuti Bersama Idul Fitri 1447 Hijriah", "Collective leave under the 2026 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2026", false, "Confirmed"},
			{"03-24", "", "Optional", "Cuti Bersama Idul Fitri 1447 Hijriah", "Collective leave under the 2026 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2026", false, "Confirmed"},
			{"05-15", "", "Optional", "Cuti Bersama Kenaikan Yesus Kristus", "Collective leave under the 2026 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2026", false, "Confirmed"},
			{"05-28", "", "Optional", "Cuti Bersama Idul Adha 1447 Hijriah", "Collective leave under the 2026 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2026", false, "Confirmed"},
			{"12-24", "", "Optional", "Cuti Bersama Kelahiran Yesus Kristus", "Collective leave under the 2026 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2026", false, "Confirmed"},
		}
	case 2027:
		national = []event{
			{"01-01", "", "National", "Tahun Baru 2027 Masehi", "", "ID-2027", false, "Confirmed"},
			{"01-05", "", "National", "Isra Mikraj Nabi Muhammad S.A.W. 1448 Hijriah", "", "ID-2027", false, "Confirmed"},
			{"02-06", "", "National", "Tahun Baru Imlek 2578 Kongzili", "", "ID-2027", false, "Confirmed"},
			{"03-08", "", "National", "Hari Suci Nyepi (Tahun Baru Saka 1949)", "", "ID-2027", false, "Confirmed"},
			{"03-10", "", "National", "Idul Fitri 1448 Hijriah", "", "ID-2027", false, "Confirmed"},
			{"03-11", "", "National", "Idul Fitri 1448 Hijriah", "", "ID-2027", false, "Confirmed"},
			{"03-26", "", "National", "Wafat Yesus Kristus", "", "ID-2027", false, "Confirmed"},
			{"03-28", "", "National", "Kebangkitan Yesus Kristus (Paskah)", "", "ID-2027", false, "Confirmed"},
			{"05-01", "", "National", "Hari Buruh Internasional", "", "ID-2027", false, "Confirmed"},
			{"05-06", "", "National", "Kenaikan Yesus Kristus", "", "ID-2027", false, "Confirmed"},
			{"05-17", "", "National", "Idul Adha 1448 Hijriah", "", "ID-2027", false, "Confirmed"},
			{"05-20", "", "National", "Hari Raya Waisak 2571 BE", "", "ID-2027", false, "Confirmed"},
			{"06-01", "", "National", "Hari Lahir Pancasila", "", "ID-2027", false, "Confirmed"},
			{"06-06", "", "National", "1 Muharam Tahun Baru Islam 1449 Hijriah", "", "ID-2027", false, "Confirmed"},
			{"08-15", "", "National", "Maulid Nabi Muhammad S.A.W.", "", "ID-2027", false, "Confirmed"},
			{"08-17", "", "National", "Proklamasi Kemerdekaan", "", "ID-2027", false, "Confirmed"},
			{"12-25", "", "National", "Kelahiran Yesus Kristus", "", "ID-2027", false, "Confirmed"},
			{"12-26", "", "National", "Isra Mikraj Nabi Muhammad S.A.W. 1449 Hijriah", "", "ID-2027", false, "Confirmed"},
		}
		leave = []event{
			{"02-05", "", "Optional", "Cuti Bersama Tahun Baru Imlek 2578 Kongzili", "Collective leave under the 2027 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2027", false, "Confirmed"},
			{"03-09", "", "Optional", "Cuti Bersama Idul Fitri 1448 Hijriah", "Collective leave under the 2027 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2027", false, "Confirmed"},
			{"03-12", "", "Optional", "Cuti Bersama Idul Fitri 1448 Hijriah", "Collective leave under the 2027 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2027", false, "Confirmed"},
			{"03-15", "", "Optional", "Cuti Bersama Idul Fitri 1448 Hijriah", "Collective leave under the 2027 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2027", false, "Confirmed"},
			{"03-25", "", "Optional", "Cuti Bersama Wafat Yesus Kristus", "Collective leave under the 2027 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2027", false, "Confirmed"},
			{"05-18", "", "Optional", "Cuti Bersama Idul Adha 1448 Hijriah", "Collective leave under the 2027 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2027", false, "Confirmed"},
			{"05-19", "", "Optional", "Cuti Bersama Hari Raya Waisak 2571 BE", "Collective leave under the 2027 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2027", false, "Confirmed"},
			{"12-24", "", "Optional", "Cuti Bersama Kelahiran Yesus Kristus", "Collective leave under the 2027 three-minister decree; mandatory for civil servants and optional for private-sector employees, deducted from annual leave.", "ID-2027", false, "Confirmed"},
		}
	default:
		return nil
	}
	out := make([]event, 0, len(national)+len(leave))
	for _, e := range append(national, leave...) {
		e.date = fmt.Sprintf("%d-%s", year, e.date)
		out = append(out, e)
	}
	return mergeSameDate(out)
}
