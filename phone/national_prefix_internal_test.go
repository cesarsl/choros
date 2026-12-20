package phone

import (
	"regexp"
	"testing"
)

func TestNationalPrefixPatternsCompile(t *testing.T) {
	for country, rule := range nationalPrefixRules {
		if _, err := regexp.Compile("^(?:" + rule.pattern + ")"); err != nil {
			t.Errorf("%s national-prefix pattern does not compile: %v", country, err)
		}
	}
}
