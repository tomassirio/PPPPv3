package score

import "testing"

// Each achievement's ledger ref (its id's hash) is its own.
func TestRefsDistinct(t *testing.T) {
	seen := map[int64]string{}
	for _, e := range Entries {
		if o, ok := seen[ref(e.ID)]; ok {
			t.Errorf("%s and %s share ref %d", e.ID, o, ref(e.ID))
		}
		seen[ref(e.ID)] = e.ID
	}
}
