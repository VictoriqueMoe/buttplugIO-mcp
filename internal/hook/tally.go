package hook

type (
	tally struct {
		level   float64
		counted map[string]bool
		owed    map[string]int
	}
)

func newTally(start float64) *tally {
	return &tally{level: start, counted: make(map[string]bool), owed: make(map[string]int)}
}

func (t *tally) add(final string, said []Said) int {
	found := 0

	if mentions(final) {
		t.owed[final]++
		found++
	}

	for _, spoken := range said {
		if t.counted[spoken.UUID] {
			continue
		}
		t.counted[spoken.UUID] = true

		if t.owed[spoken.Text] > 0 {
			t.owed[spoken.Text]--
			continue
		}
		found++
	}

	return found
}

func (t *tally) raise(found int, climb float64) float64 {
	t.level = min(1, t.level+float64(found)*climb)

	return t.level
}
