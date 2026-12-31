package studio

import "testing"

func TestT22Normalization(t *testing.T) {
	p := policy{{"کار", "word"}, {"bad", "sequence"}}
	for _, v := range []string{"کارگاه", "خوب"} {
		if p.matches(v) {
			t.Error(v)
		}
	}
	for _, v := range []string{"این کـار", "كـَار", "b‌AD", "BADly"} {
		if !p.matches(v) {
			t.Error(v)
		}
	}
	if !p.blocks(object{"answers": object{"token": "کار"}}) {
		t.Fatal("a user-defined key skipped the rule")
	}
}
