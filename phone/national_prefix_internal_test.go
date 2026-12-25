package phone

import (
	"regexp"
	"testing"
)

func TestNationalPrefixPatternsCompile(t *testing.T) {
	for _, row := range nationalPrefixRules {
		if _, err := regexp.Compile("^(?:" + row.Value.pattern + ")"); err != nil {
			t.Errorf("%s national-prefix pattern does not compile: %v", row.Key, err)
		}
	}
}
