package kea

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/kea"
)

func TestDhcpv4SettingsPreservesUnmanagedSections(t *testing.T) {
	// Shape of /api/kea/dhcpv4/get on the router.
	current := kea.DHCPv4Settings{
		General: kea.DHCPv4General{
			Enabled: "1", ManualConfig: "0",
			Interfaces:     api.SelectedMapList{"opt3", "lan", "opt4"},
			ValidLifetime:  "86400",
			FWRules:        "1",
			DHCPSocketType: "raw",
			Compatibility:  api.SelectedMapList{""},
		},
		LeaseExpire: kea.LeaseExpire{ReclaimTimerWaitTime: "10"},
		HA:          kea.HA{Enabled: "0", MaxUnackedClients: "2"},
	}
	model := convertDhcpv4SettingsStructToSchema(&current)
	if model.ServiceSocketsMaxRetries.ValueInt64() != -1 || model.DeclineProbationPeriod.ValueInt64() != -1 ||
		model.ValidLifetime.ValueInt64() != 86400 || len(model.Compatibility.Elements()) != 0 || len(model.Interfaces.Elements()) != 3 {
		t.Errorf("unexpected model: %+v", model)
	}

	out := current
	applyDhcpv4SettingsToStruct(model, &out)
	if out.LeaseExpire.ReclaimTimerWaitTime != "10" || out.HA.MaxUnackedClients != "2" {
		t.Errorf("unmanaged sections changed: %+v", out)
	}
	g := out.General
	if g.ServiceSocketsMaxRetries != "" || g.DeclineProbationPeriod != "" || g.ValidLifetime != "86400" ||
		g.DHCPSocketType != "raw" || len(g.Compatibility) != 0 || len(g.Interfaces) != 3 || g.FWRules != "1" {
		t.Errorf("unexpected general: %+v", g)
	}
}

func TestDhcpv6SettingsRoundTrip(t *testing.T) {
	current := kea.DHCPv6Settings{
		General: kea.DHCPv6General{
			Enabled: "1", ManualConfig: "0",
			Interfaces:             api.SelectedMapList{"lan"},
			ValidLifetime:          "4000",
			DeclineProbationPeriod: "600",
			MacSources:             api.SelectedMapList{"ipv6-link-local"},
			FWRules:                "1",
		},
	}
	model := convertDhcpv6SettingsStructToSchema(&current)
	out := kea.DHCPv6Settings{}
	applyDhcpv6SettingsToStruct(model, &out)
	g := out.General
	if g.DeclineProbationPeriod != "600" || len(g.MacSources) != 1 || g.MacSources[0] != "ipv6-link-local" || g.ValidLifetime != "4000" {
		t.Errorf("round trip mismatch: %+v", g)
	}
}
