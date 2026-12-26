package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

// Korea's 2026-2030 statutory public holidays use the official lunar calendar
// dates published by KASI and substitute-holiday rules in Presidential Decree.
func korea(year int) []event {
	type holiday struct {
		date, name, note string
		eligible         bool
		sundayOnly       bool
	}

	lunar := map[int]struct{ seollal, buddha, chuseok string }{
		2026: {"02-17", "05-24", "09-25"},
		2027: {"02-07", "05-13", "09-15"},
		2028: {"01-27", "05-02", "10-03"},
		2029: {"02-13", "05-20", "09-22"},
		2030: {"02-03", "05-09", "09-12"},
	}
	dates, ok := lunar[year]
	if !ok {
		return nil
	}
	lunarSource, lunarStatus := "KR-KASI", "Calculated"
	if year == 2026 || year == 2027 {
		lunarSource, lunarStatus = fmt.Sprintf("KR-%d", year), "Confirmed"
	}
	var base []holiday
	add := func(date, name string, eligible bool) {
		base = append(base, holiday{date: date, name: name, eligible: eligible})
	}
	add("01-01", "신정", false)
	add("03-01", "삼일절", true)
	add("05-01", "노동절", true)
	add("05-05", "어린이날", true)
	add("06-06", "현충일", false)
	add("07-17", "제헌절", true)
	add("08-15", "광복절", true)
	add("10-03", "개천절", true)
	add("10-09", "한글날", true)
	add("12-25", "기독탄신일", true)
	add(dates.buddha, "부처님오신날", true)
	// Seollal and Chuseok are three-day spans. Only Sunday or a weekday
	// overlap triggers a substitute; Saturday alone does not.
	for _, span := range []struct{ date, name string }{{dates.seollal, "설날 연휴"}, {dates.chuseok, "추석 연휴"}} {
		center, _ := time.Parse("2006-01-02", fmt.Sprintf("%d-%s", year, span.date))
		for offset := -1; offset <= 1; offset++ {
			day := center.AddDate(0, 0, offset)
			base = append(base, holiday{date: day.Format("01-02"), name: span.name, sundayOnly: true})
		}
	}
	// Add the statutory election holidays that have a scheduled date in this
	// coverage window: local elections in 2026/2030 and the general election in 2028.
	if date := map[int]string{2026: "06-03", 2028: "04-12", 2030: "06-12"}[year]; date != "" {
		base = append(base, holiday{date: date, name: "선거일"})
	}

	out := make([]event, 0, len(base)+8)
	// Determine all collisions before generating substitutes, so an overlap
	// holiday can trigger even when it is not a weekend.
	byDate := make(map[string][]holiday)
	for _, h := range base {
		byDate[fmt.Sprintf("%d-%s", year, h.date)] = append(byDate[fmt.Sprintf("%d-%s", year, h.date)], h)
		eventSource, eventStatus := "KR-ACT", "Confirmed"
		if h.name == "노동절" {
			eventSource = "KR-LAB"
		}
		if h.date == dates.seollal || h.date == dates.buddha || h.date == dates.chuseok || h.name == "설날 연휴" || h.name == "추석 연휴" || h.name == "선거일" {
			eventSource, eventStatus = lunarSource, lunarStatus
		}
		if h.name == "선거일" && year == 2030 {
			eventSource, eventStatus = "KR-ELECT", "Calculated"
		}
		out = append(out, event{date: fmt.Sprintf("%d-%s", year, h.date), kind: "National", name: h.name, source: eventSource, status: eventStatus})
	}
	seen := make(map[string]string)
	triggers := make(map[string]string)
	for _, h := range base {
		date, _ := time.Parse("2006-01-02", fmt.Sprintf("%d-%s", year, h.date))
		trigger := false
		if h.eligible {
			trigger = date.Weekday() == time.Saturday || date.Weekday() == time.Sunday || (date.Weekday() != time.Saturday && date.Weekday() != time.Sunday && len(byDate[date.Format("2006-01-02")]) > 1)
		} else if h.sundayOnly {
			trigger = date.Weekday() == time.Sunday || (date.Weekday() != time.Saturday && date.Weekday() != time.Sunday && len(byDate[date.Format("2006-01-02")]) > 1)
		}
		if !trigger {
			continue
		}
		key := date.Format("2006-01-02")
		if previous := triggers[key]; previous == "" {
			triggers[key] = h.name
		} else if !strings.Contains(previous, h.name) {
			triggers[key] = previous + "; " + h.name
		}
	}
	for _, key := range slices.Sorted(maps.Keys(triggers)) {
		underlying := triggers[key]
		date, _ := time.Parse("2006-01-02", key)
		candidate := date.AddDate(0, 0, 1)
		for candidate.Weekday() == time.Saturday || candidate.Weekday() == time.Sunday || len(byDate[candidate.Format("2006-01-02")]) > 0 || seen[candidate.Format("2006-01-02")] != "" {
			candidate = candidate.AddDate(0, 0, 1)
		}
		seen[candidate.Format("2006-01-02")] = underlying
	}
	for date, underlying := range seen {
		out = append(out, event{date: date, kind: "National", name: "대체공휴일", note: underlying, source: "KR-DEC", observed: true, status: "Calculated"})
	}
	return mergeSameDate(out)
}

// Taiwan's national holidays and compensatory days are included only for
// years with a published DGPA calendar. Indigenous ceremonial leave is
// ethnicity-specific and is not part of the national calendar.
func taiwan(year int) []event {
	var entries []event
	switch year {
	case 2026:
		entries = []event{
			{"01-01", "", "National", "中華民國開國紀念日", "", "TW-2026", false, "Confirmed"},
			{"02-15", "", "National", "小年夜", "", "TW-2026", false, "Confirmed"},
			{"02-16", "", "National", "除夕及春節", "", "TW-2026", false, "Confirmed"},
			{"02-17", "", "National", "除夕及春節", "", "TW-2026", false, "Confirmed"},
			{"02-18", "", "National", "除夕及春節", "", "TW-2026", false, "Confirmed"},
			{"02-19", "", "National", "除夕及春節", "", "TW-2026", false, "Confirmed"},
			{"02-20", "", "National", "小年夜", "Compensatory day for 小年夜.", "TW-2026", true, "Confirmed"},
			{"02-27", "", "National", "和平紀念日", "Compensatory day for 和平紀念日.", "TW-2026", true, "Confirmed"},
			{"02-28", "", "National", "和平紀念日", "", "TW-2026", false, "Confirmed"},
			{"04-03", "", "National", "兒童節", "Compensatory day for 兒童節.", "TW-2026", true, "Confirmed"},
			{"04-04", "", "National", "兒童節", "", "TW-2026", false, "Confirmed"},
			{"04-05", "", "National", "清明節", "", "TW-2026", false, "Confirmed"},
			{"04-06", "", "National", "清明節", "Compensatory day for 清明節.", "TW-2026", true, "Confirmed"},
			{"05-01", "", "National", "勞動節", "", "TW-2026", false, "Confirmed"},
			{"06-19", "", "National", "端午節", "", "TW-2026", false, "Confirmed"},
			{"09-25", "", "National", "中秋節", "", "TW-2026", false, "Confirmed"},
			{"09-28", "", "National", "孔子誕辰紀念日／教師節", "", "TW-2026", false, "Confirmed"},
			{"10-09", "", "National", "國慶日", "Compensatory day for 國慶日.", "TW-2026", true, "Confirmed"},
			{"10-10", "", "National", "國慶日", "", "TW-2026", false, "Confirmed"},
			{"10-25", "", "National", "臺灣光復暨金門古寧頭大捷紀念日", "", "TW-2026", false, "Confirmed"},
			{"10-26", "", "National", "臺灣光復暨金門古寧頭大捷紀念日", "Compensatory day for 臺灣光復暨金門古寧頭大捷紀念日.", "TW-2026", true, "Confirmed"},
			{"12-25", "", "National", "行憲紀念日", "", "TW-2026", false, "Confirmed"},
		}
	case 2027:
		entries = []event{
			{"01-01", "", "National", "中華民國開國紀念日", "", "TW-2027", false, "Confirmed"},
			{"02-04", "", "National", "小年夜", "", "TW-2027", false, "Confirmed"},
			{"02-05", "", "National", "除夕及春節", "", "TW-2027", false, "Confirmed"},
			{"02-06", "", "National", "除夕及春節", "", "TW-2027", false, "Confirmed"},
			{"02-07", "", "National", "除夕及春節", "", "TW-2027", false, "Confirmed"},
			{"02-08", "", "National", "除夕及春節", "", "TW-2027", false, "Confirmed"},
			{"02-09", "", "National", "除夕及春節", "Compensatory day for 除夕及春節.", "TW-2027", true, "Confirmed"},
			{"02-10", "", "National", "除夕及春節", "Compensatory day for 除夕及春節.", "TW-2027", true, "Confirmed"},
			{"02-28", "", "National", "和平紀念日", "", "TW-2027", false, "Confirmed"},
			{"03-01", "", "National", "和平紀念日", "Compensatory day for 和平紀念日.", "TW-2027", true, "Confirmed"},
			{"04-04", "", "National", "兒童節", "", "TW-2027", false, "Confirmed"},
			{"04-05", "", "National", "清明節", "", "TW-2027", false, "Confirmed"},
			{"04-06", "", "National", "兒童節", "Compensatory day for 兒童節.", "TW-2027", true, "Confirmed"},
			{"04-30", "", "National", "勞動節", "Compensatory day for 勞動節.", "TW-2027", true, "Confirmed"},
			{"05-01", "", "National", "勞動節", "", "TW-2027", false, "Confirmed"},
			{"06-09", "", "National", "端午節", "", "TW-2027", false, "Confirmed"},
			{"09-15", "", "National", "中秋節", "", "TW-2027", false, "Confirmed"},
			{"09-28", "", "National", "孔子誕辰紀念日／教師節", "", "TW-2027", false, "Confirmed"},
			{"10-10", "", "National", "國慶日", "", "TW-2027", false, "Confirmed"},
			{"10-11", "", "National", "國慶日", "Compensatory day for 國慶日.", "TW-2027", true, "Confirmed"},
			{"10-25", "", "National", "臺灣光復暨金門古寧頭大捷紀念日", "", "TW-2027", false, "Confirmed"},
			{"12-24", "", "National", "行憲紀念日", "Compensatory day for 行憲紀念日.", "TW-2027", true, "Confirmed"},
			{"12-25", "", "National", "行憲紀念日", "", "TW-2027", false, "Confirmed"},
			{"12-31", "", "National", "中華民國開國紀念日", "Compensatory day for 中華民國開國紀念日.", "TW-2027", true, "Confirmed"},
		}
	default:
		return nil
	}
	out := make([]event, 0, len(entries))
	for _, e := range entries {
		e.date = fmt.Sprintf("%d-%s", year, e.date)
		out = append(out, e)
	}
	return mergeSameDate(out)
}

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
