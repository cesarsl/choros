package main

import (
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestParseISO6709(t *testing.T) {
	c, err := parseISO6709("-2332-04637")
	if err != nil {
		t.Fatalf("parseISO6709(-2332-04637): %v", err)
	}
	if math.Abs(c.Lat-(-23.5333)) > 0.001 || math.Abs(c.Lon-(-46.6167)) > 0.001 {
		t.Fatalf("unexpected coords: %+v", c)
	}

	c2, err := parseISO6709("+353916+1394441")
	if err != nil {
		t.Fatalf("parseISO6709(+353916+1394441): %v", err)
	}
	if math.Abs(c2.Lat-35.6544) > 0.001 || math.Abs(c2.Lon-139.7447) > 0.001 {
		t.Fatalf("unexpected coords with seconds: %+v", c2)
	}

	for _, bad := range []string{"", "+12", "+12345678901", "+ab12+01234", "+1234+0123"} {
		if _, err := parseISO6709(bad); err == nil {
			t.Errorf("expected parseISO6709(%q) to fail", bad)
		}
	}
}

func TestParseHelpers(t *testing.T) {
	if got := stripAllWhitespace(" 1\t2\n3\r4 "); got != "1234" {
		t.Fatalf("stripAllWhitespace = %q, want 1234", got)
	}
	if got := parsePossibleLengths("7, [9-11], 13"); !slices.Equal(got, []int{7, 9, 10, 11, 13}) {
		t.Fatalf("parsePossibleLengths = %v", got)
	}

	orderTests := map[string]string{
		"dd/MM/y":       "DMY",
		"M/d/yy":        "MDY",
		"y-MM-dd":       "YMD",
		"y'年'M'月'd'日'":  "YMD",
		"dd 'de' MMM y": "DMY",
		"unrecognized":  "DMY",
	}
	for pat, want := range orderTests {
		if got := deriveDateOrder(pat); got != want {
			t.Errorf("deriveDateOrder(%q) = %q, want %q", pat, got, want)
		}
	}
}

func TestParseCLDRNumberFormatsValidation(t *testing.T) {
	dir := t.TempDir()
	valid := `{"en-US":{"decimal":".","group":",","currencyPattern":"¤#,##0.00"},"en-IN":{"decimal":".","group":",","currencyPattern":"¤#,##,##0.00"}}`
	if err := os.WriteFile(filepath.Join(dir, "cldr_number_formats.json"), []byte(valid), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := parseCLDRNumberFormats(dir)
	if err != nil || len(got) != 2 {
		t.Fatalf("parseCLDRNumberFormats(valid) = (%v, %v)", got, err)
	}

	invalid := `{"xx":{"decimal":".","group":",","currencyPattern":"¤#,###0.00"}}`
	if err := os.WriteFile(filepath.Join(dir, "cldr_number_formats.json"), []byte(invalid), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := parseCLDRNumberFormats(dir); err == nil {
		t.Fatal("expected unsupported currency skeleton to fail")
	}
}

func TestParseTZBackwardChainedAliases(t *testing.T) {
	dir := t.TempDir()
	content := "# comment\nLink Asia/Kolkata Asia/Calcutta\nLink Asia/Calcutta Old/Calcutta\nLink America/New_York US/Eastern\n"
	if err := os.WriteFile(filepath.Join(dir, "tz_backward"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	canon := map[string]bool{"Asia/Kolkata": true, "America/New_York": true}
	got, err := parseTZBackward(dir, canon)
	if err != nil {
		t.Fatalf("parseTZBackward: %v", err)
	}
	if got["Asia/Calcutta"] != "Asia/Kolkata" || got["Old/Calcutta"] != "Asia/Kolkata" || got["US/Eastern"] != "America/New_York" {
		t.Fatalf("unexpected backward map: %v", got)
	}
}

func TestParseLibphonenumberIDDAndFormats(t *testing.T) {
	dir := t.TempDir()
	xml := `<phoneNumberMetadata><territories>
		<territory id="SG" countryCode="65" internationalPrefix="0[0-3]\d">
			<generalDesc><nationalNumberPattern>\d{8}</nationalNumberPattern></generalDesc>
			<mobile><possibleLengths national="8"/><nationalNumberPattern>8\d{7}</nationalNumberPattern><exampleNumber>81234567</exampleNumber></mobile>
		</territory>
		<territory id="TW" countryCode="886" internationalPrefix="0(?:0[25-79]|19)" nationalPrefix="0" nationalPrefixForParsing="0([1-9])" nationalPrefixTransformRule="9$1" nationalPrefixFormattingRule="$NP$FG">
			<availableFormats>
				<numberFormat pattern="(\d{3})(\d{3})(\d{3})">
					<leadingDigits>9</leadingDigits>
					<format>$1 $2 $3</format>
				</numberFormat>
			</availableFormats>
			<generalDesc><nationalNumberPattern>9\d{8}</nationalNumberPattern></generalDesc>
			<mobile><possibleLengths national="9"/><nationalNumberPattern>9\d{8}</nationalNumberPattern><exampleNumber>912345678</exampleNumber></mobile>
		</territory>
		<territory id="PW" countryCode="680" internationalPrefix="01[12]">
			<generalDesc><nationalNumberPattern>\d{7}</nationalNumberPattern></generalDesc>
			<mobile><possibleLengths national="7"/><nationalNumberPattern>7\d{6}</nationalNumberPattern><exampleNumber>7751234</exampleNumber></mobile>
		</territory>
	</territories></phoneNumberMetadata>`
	if err := os.WriteFile(filepath.Join(dir, "libphonenumber_phone_metadata.xml"), []byte(xml), 0o600); err != nil {
		t.Fatal(err)
	}
	entries, err := parseLibphonenumberMetadata(dir, map[string]bool{"SG": true, "TW": true, "PW": true})
	if err != nil || len(entries) != 3 {
		t.Fatalf("parseLibphonenumberMetadata = (%v, %v)", entries, err)
	}
	byCC := make(map[string]genPhone, len(entries))
	for _, e := range entries {
		byCC[e.Country] = e
	}
	if byCC["SG"].InternationalPrefix != "001" || byCC["TW"].InternationalPrefix != "002" || byCC["PW"].InternationalPrefix != "011" {
		t.Fatalf("unexpected regex IDD derivations: SG=%q TW=%q PW=%q",
			byCC["SG"].InternationalPrefix, byCC["TW"].InternationalPrefix, byCC["PW"].InternationalPrefix)
	}
	if len(byCC["TW"].Formats) != 1 || byCC["TW"].Formats[0].NationalPrefixRule != "$NP$FG" {
		t.Fatalf("expected inherited NationalPrefixRule on TW format: %+v", byCC["TW"].Formats)
	}
	if byCC["TW"].NationalPrefixForParsing != "0([1-9])" || byCC["TW"].NationalPrefixTransformRule != "9$1" {
		t.Fatalf("unexpected TW national-prefix parsing rule: pattern=%q transform=%q",
			byCC["TW"].NationalPrefixForParsing, byCC["TW"].NationalPrefixTransformRule)
	}
}
