package seats

import "testing"

// validSeats builds the full valid seat set for an aircraft so tests can assert
// generated seats belong to the correct layout.
func validSeats(t *testing.T, aircraft string) map[string]bool {
	t.Helper()
	l, ok := layouts[aircraft]
	if !ok {
		t.Fatalf("no layout for %q", aircraft)
	}
	set := make(map[string]bool)
	for _, s := range l.allSeats() {
		set[s] = true
	}
	return set
}

func TestGenerateReturnsThreeUniqueValidSeats(t *testing.T) {
	for aircraft := range layouts {
		// Run many iterations to catch randomness-related bugs.
		for range 500 {
			got, err := Generate(aircraft)
			if err != nil {
				t.Fatalf("%s: unexpected error: %v", aircraft, err)
			}
			if len(got) != VouchersPerFlight {
				t.Fatalf("%s: got %d seats, want %d", aircraft, len(got), VouchersPerFlight)
			}

			valid := validSeats(t, aircraft)
			seen := make(map[string]bool)
			for _, s := range got {
				if !valid[s] {
					t.Fatalf("%s: seat %q is not valid for layout", aircraft, s)
				}
				if seen[s] {
					t.Fatalf("%s: seat %q was repeated", aircraft, s)
				}
				seen[s] = true
			}
		}
	}
}

func TestGenerateRejectsUnknownAircraft(t *testing.T) {
	if _, err := Generate("Concorde"); err != ErrUnknownAircraft {
		t.Fatalf("got %v, want ErrUnknownAircraft", err)
	}
}

func TestATRExcludesInvalidColumns(t *testing.T) {
	// ATR only has columns A, C, D, F — B and E must never appear.
	valid := validSeats(t, "ATR")
	for _, bad := range []string{"5B", "10E", "1B", "18E"} {
		if valid[bad] {
			t.Fatalf("ATR layout should not contain %q", bad)
		}
	}
}
