package aviation

import (
	"encoding/json"
	"testing"
)

func TestOverflightFlightRules(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  FlightRules
	}{
		{`{}`, FlightRulesIFR},
		{`{"flight_rules":"IFR"}`, FlightRulesIFR},
		{`{"flight_rules":"VFR"}`, FlightRulesVFR},
	} {
		var of Overflight
		if err := json.Unmarshal([]byte(tc.input), &of); err != nil {
			t.Fatal(err)
		}
		if got := of.FlightRules(); got != tc.want {
			t.Fatalf("%s: got %v want %v", tc.input, got, tc.want)
		}
	}
}
