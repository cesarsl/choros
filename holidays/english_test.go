package holidays

import "testing"

func TestEnglishNamesStrictlySorted(t *testing.T) {
	for i := 1; i < len(englishNames); i++ {
		if englishNames[i-1].Key >= englishNames[i].Key {
			t.Errorf("englishNames keys are not strictly sorted at %q then %q", englishNames[i-1].Key, englishNames[i].Key)
		}
	}
}
