package main

import (
	"io"
	"testing"
)

const maxFuzzInput = 64 << 10

func boundedFuzzInput(data []byte) []byte {
	if len(data) > maxFuzzInput {
		return data[:maxFuzzInput]
	}
	return data
}

func FuzzHolidayParsers(f *testing.F) {
	f.Add([]byte(`{"success":true,"result":{"total":1,"records":[{"date":"2026-01-01","holiday":"New Year's Day"}]}}`))
	f.Add([]byte(`{"2026-07-14":"14 juillet"}`))
	f.Add([]byte(`{"england-and-wales":{"events":[{"date":"2026-12-28","title":"Boxing Day","notes":"Substitute day"}]}}`))
	f.Add([]byte("国民の祝日・休日月日,国民の祝日・休日名称\r\n2026/1/1,元日\r\n"))
	f.Add([]byte(`<documento><texto><table><tr><td>2026</td></tr></table></texto></documento>`))
	f.Add([]byte("date,region,kind,name,note,source,observed,status\n2026-01-01,,National,New Year,,,false,\n"))
	f.Fuzz(func(t *testing.T, input []byte) {
		data := boundedFuzzInput(input)
		_, _ = parseSingapore(data, "2026")
		_, _ = parseFrance(data)
		_, _ = parseBritain(data)
		_, _ = parseBrazil(data, data)
		_, _ = parseOPM(data)
		_, _ = parseSpainBOE(data, 2026, "BOE-2026")
		_, _ = parseJapan(data)
		_, _ = decodeJapanHolidayName(data)
		_, _ = decodeCalendar("US", data)
	})
}

func FuzzNoticeParsers(f *testing.F) {
	f.Add([]byte(`<p><a href="https://www.in.gov.br/portaria-mgi-test">Portaria</a></p><p>feriados nacionais e ponto facultativo</p>`))
	f.Add([]byte(`Edição nr 1 de 01/01/2028 - Pág. 1`))
	f.Add([]byte(`Public holidays in Germany 2028`))
	f.Fuzz(func(t *testing.T, input []byte) {
		data := boundedFuzzInput(input)
		_, _ = holidayNotices(data)
		_, _ = gazetteEditions(data)
		for _, idx := range scheduleIndexes {
			_ = idx.check(data, io.Discard)
		}
	})
}

func FuzzCoordinateAndLengthParsers(f *testing.F) {
	for _, seed := range []string{"-2332-04637", "+353916+1394441", "", "[7-9], 11", "[0-9223372036854775807]", "[-9223372036854775808-9223372036854775807]", "[9223372036854775806-9223372036854775807]"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > maxFuzzInput {
			input = input[:maxFuzzInput]
		}
		_, _ = parseISO6709(input)
		_, _ = parseDMS(input, true)
		_, _ = parseDMS(input, false)
		_ = parsePossibleLengths(input)
	})
}

func TestParsePossibleLengthsBoundsRange(t *testing.T) {
	if got := parsePossibleLengths("[1-1000000000]"); len(got) != 0 {
		t.Fatalf("unbounded range returned %d values", len(got))
	}
	if got := parsePossibleLengths("[-9223372036854775808-9223372036854775807]"); len(got) != 0 {
		t.Fatalf("overflowing range returned %d values", len(got))
	}
	if got := parsePossibleLengths("[9223372036854775806-9223372036854775807]"); len(got) != 2 {
		t.Fatalf("MaxInt boundary range returned %d values, want 2", len(got))
	}
}
