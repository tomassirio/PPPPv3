package app

import "testing"

func TestTagOf(t *testing.T) {
	for name, want := range map[string]string{
		"Ana López":            "Ana",
		"jo_99 the second":     "jo_99",
		"Tomás Sirio":          "Toms", // ASCII only until handles (social plan 2)
		"Maximiliano-Augustus": "MaximilianoAugus",
		"":                     "PIB",
		"  ":                   "PIB",
		"Ñ":                    "PIB",
	} {
		if got := tagOf(name); got != want {
			t.Errorf("tagOf(%q) = %q, want %q", name, got, want)
		}
	}
}
