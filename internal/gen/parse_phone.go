package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type emergencyInfo struct {
	Numbers []string
	Pattern string
}

func parseLibphonenumberEmergency(dataDir string) (map[string]emergencyInfo, error) {
	path := filepath.Join(dataDir, "libphonenumber_short_numbers.xml")
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var raw struct {
		Territories struct {
			List []struct {
				ID        string `xml:"id,attr"`
				Emergency *struct {
					PossibleLengths struct {
						National string `xml:"national,attr"`
					} `xml:"possibleLengths"`
					ExampleNumber string `xml:"exampleNumber"`
					Pattern       string `xml:"nationalNumberPattern"`
				} `xml:"emergency"`
			} `xml:"territory"`
		} `xml:"territories"`
	}
	dec := xml.NewDecoder(bytes.NewReader(b))
	if err := dec.Decode(&raw); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}

	out := make(map[string]emergencyInfo, len(raw.Territories.List))
	for _, t := range raw.Territories.List {
		if t.ID == "" || t.Emergency == nil {
			continue
		}
		pat := stripAllWhitespace(t.Emergency.Pattern)
		if pat == "" {
			continue
		}
		re, err := regexp.Compile("^(?:" + pat + ")$")
		if err != nil {
			return nil, fmt.Errorf("compile emergency regex for %s (%q): %w", t.ID, pat, err)
		}
		lengths := parsePossibleLengths(t.Emergency.PossibleLengths.National)
		var nums []string
		for _, l := range lengths {
			if l < 1 || l > 4 {
				continue
			}
			limit := 1
			for range l {
				limit *= 10
			}
			var matches []string
			for v := 0; v < limit; v++ {
				cand := fmt.Sprintf("%0*d", l, v)
				if re.MatchString(cand) {
					matches = append(matches, cand)
				}
			}
			if len(matches) <= 25 {
				nums = append(nums, matches...)
			}
		}
		ex := strings.TrimSpace(t.Emergency.ExampleNumber)
		if ex != "" && !slices.Contains(nums, ex) {
			nums = append(nums, ex)
		}
		slices.Sort(nums)
		out[t.ID] = emergencyInfo{
			Numbers: nums,
			Pattern: pat,
		}
	}
	return out, nil
}
func stripAllWhitespace(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case ' ', '\t', '\n', '\r':
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}
func parsePossibleLengths(spec string) []int {
	var out []int
	for part := range strings.SplitSeq(spec, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if strings.HasPrefix(part, "[") && strings.HasSuffix(part, "]") {
			inner := part[1 : len(part)-1]
			if bounds := strings.SplitN(inner, "-", 2); len(bounds) == 2 {
				lo, err1 := strconv.Atoi(bounds[0])
				hi, err2 := strconv.Atoi(bounds[1])
				if err1 == nil && err2 == nil && lo <= hi && uint(hi)-uint(lo) <= 1000 {
					for l := lo; ; l++ {
						out = append(out, l)
						if l == hi {
							break
						}
					}
				}
			}
			continue
		}
		if v, err := strconv.Atoi(part); err == nil {
			out = append(out, v)
		}
	}
	return out
}

type genPhoneFormat struct {
	Pattern            string
	Format             string
	IntlFormat         string
	LeadingDigits      string
	NationalPrefixRule string
}
type genPhoneTypes struct {
	FixedLine      string
	Mobile         string
	TollFree       string
	PremiumRate    string
	SharedCost     string
	VoIP           string
	PersonalNumber string
	Pager          string
	UAN            string
	Voicemail      string
}
type genPhone struct {
	SpecificPattern             string
	Country                     string
	CallingCode                 string
	MainCountry                 bool
	InternationalPrefix         string
	NationalPrefix              string
	NationalPrefixForParsing    string
	NationalPrefixTransformRule string
	NationalPrefixRule          string
	LeadingDigits               string
	NationalPattern             string
	NationalLengths             []int
	ExampleNumber               string
	Types                       genPhoneTypes
	Formats                     []genPhoneFormat
}

func parseLibphonenumberMetadata(dataDir string, validAlpha2 map[string]bool) ([]genPhone, error) {
	path := filepath.Join(dataDir, "libphonenumber_phone_metadata.xml")
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	type phoneDesc struct {
		PossibleLengths struct {
			National string `xml:"national,attr"`
		} `xml:"possibleLengths"`
		ExampleNumber         string `xml:"exampleNumber"`
		NationalNumberPattern string `xml:"nationalNumberPattern"`
	}
	type rawNumFormat struct {
		Pattern            string   `xml:"pattern,attr"`
		NationalPrefixRule string   `xml:"nationalPrefixFormattingRule,attr"`
		LeadingDigits      []string `xml:"leadingDigits"`
		Format             string   `xml:"format"`
		IntlFormat         string   `xml:"intlFormat"`
	}
	var raw struct {
		Territories struct {
			List []struct {
				ID                           string `xml:"id,attr"`
				CountryCode                  string `xml:"countryCode,attr"`
				MainCountryForCode           string `xml:"mainCountryForCode,attr"`
				InternationalPrefix          string `xml:"internationalPrefix,attr"`
				PreferredInternationalPrefix string `xml:"preferredInternationalPrefix,attr"`
				NationalPrefix               string `xml:"nationalPrefix,attr"`
				NationalPrefixForParsing     string `xml:"nationalPrefixForParsing,attr"`
				NationalPrefixTransformRule  string `xml:"nationalPrefixTransformRule,attr"`
				NationalPrefixRule           string `xml:"nationalPrefixFormattingRule,attr"`
				LeadingDigits                string `xml:"leadingDigits,attr"`
				AvailableFormats             struct {
					Formats []rawNumFormat `xml:"numberFormat"`
				} `xml:"availableFormats"`
				GeneralDesc    phoneDesc `xml:"generalDesc"`
				FixedLine      phoneDesc `xml:"fixedLine"`
				Mobile         phoneDesc `xml:"mobile"`
				TollFree       phoneDesc `xml:"tollFree"`
				PremiumRate    phoneDesc `xml:"premiumRate"`
				SharedCost     phoneDesc `xml:"sharedCost"`
				PersonalNumber phoneDesc `xml:"personalNumber"`
				VoIP           phoneDesc `xml:"voip"`
				Pager          phoneDesc `xml:"pager"`
				UAN            phoneDesc `xml:"uan"`
				Voicemail      phoneDesc `xml:"voicemail"`
			} `xml:"territory"`
		} `xml:"territories"`
	}
	if err := xml.Unmarshal(b, &raw); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}

	stripWS := func(s string) string {
		var sb strings.Builder
		for i := 0; i < len(s); i++ {
			c := s[i]
			if c != ' ' && c != '\t' && c != '\n' && c != '\r' {
				sb.WriteByte(c)
			}
		}
		return sb.String()
	}
	isDigits := func(s string) bool {
		if s == "" {
			return false
		}
		for i := 0; i < len(s); i++ {
			if s[i] < '0' || s[i] > '9' {
				return false
			}
		}
		return true
	}

	out := make([]genPhone, 0, len(raw.Territories.List))
	for _, t := range raw.Territories.List {
		if len(t.ID) != 2 || !validAlpha2[t.ID] || t.CountryCode == "" {
			continue
		}
		idd := strings.ReplaceAll(strings.TrimSpace(t.PreferredInternationalPrefix), "~", "")
		if !isDigits(idd) {
			rawIDD := strings.ReplaceAll(strings.TrimSpace(t.InternationalPrefix), "~", "")
			switch {
			case isDigits(rawIDD):
				idd = rawIDD
			case strings.HasPrefix(rawIDD, "00"):
				idd = "00"
			case rawIDD != "":
				idd = ""
				if re, err := regexp.Compile("^(?:" + rawIDD + ")$"); err == nil {
					for _, cand := range []string{"00", "001", "002", "011"} {
						if re.MatchString(cand) {
							idd = cand
							break
						}
					}
				}
			default:
				idd = ""
			}
		}

		lenSet := make(map[int]bool)
		descs := []phoneDesc{
			t.GeneralDesc, t.FixedLine, t.Mobile, t.TollFree, t.PremiumRate,
			t.SharedCost, t.PersonalNumber, t.VoIP, t.Pager, t.UAN, t.Voicemail,
		}
		for _, d := range descs {
			for _, l := range parsePossibleLengths(d.PossibleLengths.National) {
				if l > 0 {
					lenSet[l] = true
				}
			}
		}
		var patterns []string
		for _, d := range descs[1:] {
			if pattern := stripWS(d.NationalNumberPattern); pattern != "" && !slices.Contains(patterns, pattern) {
				patterns = append(patterns, pattern)
			}
		}
		lengths := make([]int, 0, len(lenSet))
		for l := range lenSet {
			lengths = append(lengths, l)
		}
		slices.Sort(lengths)

		example := stripWS(t.Mobile.ExampleNumber)
		if example == "" {
			example = stripWS(t.FixedLine.ExampleNumber)
		}

		var formats []genPhoneFormat
		for _, nf := range t.AvailableFormats.Formats {
			ld := ""
			if len(nf.LeadingDigits) > 0 {
				ld = stripWS(nf.LeadingDigits[len(nf.LeadingDigits)-1])
			}
			npRule := strings.TrimSpace(nf.NationalPrefixRule)
			if npRule == "" {
				npRule = strings.TrimSpace(t.NationalPrefixRule)
			}
			formats = append(formats, genPhoneFormat{
				Pattern:            stripWS(nf.Pattern),
				Format:             strings.TrimSpace(nf.Format),
				IntlFormat:         strings.TrimSpace(nf.IntlFormat),
				LeadingDigits:      ld,
				NationalPrefixRule: npRule,
			})
		}

		out = append(out, genPhone{
			SpecificPattern:             strings.Join(patterns, "|"),
			Country:                     t.ID,
			CallingCode:                 t.CountryCode,
			MainCountry:                 t.MainCountryForCode == "true",
			InternationalPrefix:         idd,
			NationalPrefix:              strings.TrimSpace(t.NationalPrefix),
			NationalPrefixForParsing:    stripWS(t.NationalPrefixForParsing),
			NationalPrefixTransformRule: strings.TrimSpace(t.NationalPrefixTransformRule),
			NationalPrefixRule:          strings.TrimSpace(t.NationalPrefixRule),
			LeadingDigits:               stripWS(t.LeadingDigits),
			NationalPattern:             stripWS(t.GeneralDesc.NationalNumberPattern),
			NationalLengths:             lengths,
			ExampleNumber:               example,
			Types: genPhoneTypes{
				FixedLine:      stripWS(t.FixedLine.NationalNumberPattern),
				Mobile:         stripWS(t.Mobile.NationalNumberPattern),
				TollFree:       stripWS(t.TollFree.NationalNumberPattern),
				PremiumRate:    stripWS(t.PremiumRate.NationalNumberPattern),
				SharedCost:     stripWS(t.SharedCost.NationalNumberPattern),
				VoIP:           stripWS(t.VoIP.NationalNumberPattern),
				PersonalNumber: stripWS(t.PersonalNumber.NationalNumberPattern),
				Pager:          stripWS(t.Pager.NationalNumberPattern),
				UAN:            stripWS(t.UAN.NationalNumberPattern),
				Voicemail:      stripWS(t.Voicemail.NationalNumberPattern),
			},
			Formats: formats,
		})
	}
	slices.SortFunc(out, func(a, b genPhone) int {
		return strings.Compare(a.Country, b.Country)
	})
	return out, nil
}
