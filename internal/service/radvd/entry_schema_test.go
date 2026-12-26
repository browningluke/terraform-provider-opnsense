package radvd

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/radvd"
)

// OPNsense before 26.1.7 has no AdvCurHopLimit and returns it empty; radvd then
// uses 64, so the read reports the default instead of drifting to -1.
func TestConvertEntryStructToSchemaHopLimit(t *testing.T) {
	for _, tc := range []struct {
		name     string
		hopLimit string
		want     int64
	}{
		{"26.1.7+", "32", 32},
		{"26.1.7+ unspecified", "0", 0},
		{"before 26.1.7", "", 64},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := convertEntryStructToSchema(&radvd.Entry{
				Interface: api.SelectedMap("opt1"),
				HopLimit:  tc.hopLimit,
			})
			if err != nil {
				t.Fatal(err)
			}
			if got.HopLimit.ValueInt64() != tc.want {
				t.Fatalf("hop_limit = %d, want %d", got.HopLimit.ValueInt64(), tc.want)
			}
			if got.Nat64PrefixLifetime.ValueInt64() != -1 {
				t.Fatalf("nat64_prefix_lifetime = %d, want -1", got.Nat64PrefixLifetime.ValueInt64())
			}
		})
	}
}
