package acmeclient

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/acmeclient"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestParameters(t *testing.T) {
	v := &acmeclient.Validation{Name: "keep", DnsService: "dns_cf", DnsCfKey: "stale"}
	m := types.MapValueMust(types.StringType, map[string]attr.Value{"dns_cf_token": types.StringValue("tok")})
	if err := setParameters(m, v, isDNSParameter); err != nil {
		t.Fatal(err)
	}
	if v.DnsCfToken != "tok" || v.DnsCfKey != "" || v.Name != "keep" || v.DnsService != "dns_cf" {
		t.Fatalf("set: %+v", v)
	}
	if got := getParameters(v, isDNSParameter); !got.Equal(m) {
		t.Fatalf("get = %v, want %v", got, m)
	}

	for _, bad := range []string{"dns_cf_tokn", "dns_service", "name"} {
		m := types.MapValueMust(types.StringType, map[string]attr.Value{bad: types.StringValue("x")})
		if err := setParameters(m, &acmeclient.Validation{}, isDNSParameter); err == nil {
			t.Errorf("%s: expected an unknown parameter error", bad)
		}
	}
}
