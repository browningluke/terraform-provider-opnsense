package bind

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/bind"
)

// Shape of /api/bind/general/get on the router (secret replaced).
func testGeneralSettings() bind.GeneralSettings {
	return bind.GeneralSettings{
		Enabled: "1", DisableV6: "1", EnableRpz: "1",
		ListenV4: api.SelectedMapList{"127.0.0.1"}, ListenV6: api.SelectedMapList{"::1"},
		Port: "53530", Forwarders: api.SelectedMapList{""}, FilterAaaaAcl: api.SelectedMapList{""},
		FilterAaaaV4: "0", FilterAaaaV6: "0", LogSize: "5", GeneralLogLevel: "info", MaxCacheSize: "80",
		Recursion: api.SelectedMapList{}, AllowTransfer: api.SelectedMapList{}, AllowQuery: api.SelectedMapList{},
		DnssecValidation: "no", HideHostname: "0", HideVersion: "0", DisablePrefetch: "0", EnableRateLimiting: "0",
		RateLimitExcept: api.SelectedMapList{"0.0.0.0", "::"}, RndcAlgo: "hmac-sha512", RndcSecret: "c3VwZXJzZWNyZXQ=",
	}
}

func TestSettingsConvertKeepsSecretOutOfState(t *testing.T) {
	current := testGeneralSettings()
	model := convertSettingsStructToSchema(&current)
	if model.Port.ValueInt64() != 53530 || model.RateLimitCount.ValueInt64() != -1 || !model.QuerySource.IsNull() ||
		len(model.Forwarders.Elements()) != 0 || len(model.RateLimitExcept.Elements()) != 2 || model.RndcAlgorithm.ValueString() != "hmac-sha512" {
		t.Errorf("unexpected model: %+v", model)
	}

	// No new secret: the current one is sent back unchanged.
	out := current
	applySettingsToStruct(&model, &out, "")
	if out.RndcSecret != current.RndcSecret {
		t.Errorf("secret changed without a new value")
	}
	if out.Port != "53530" || out.RateLimitCount != "" || out.GeneralLogLevel != "info" || len(out.ListenV4) != 1 {
		t.Errorf("unexpected struct: %+v", out)
	}

	// New secret replaces it.
	applySettingsToStruct(&model, &out, "bmV3c2VjcmV0")
	if out.RndcSecret != "bmV3c2VjcmV0" {
		t.Errorf("secret not replaced")
	}
}
