package diagnostics_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// fakeNetflow mimics OPNsense's NetflowController: setconfig appends the local
// collector target when local collection is enabled, and reports validation
// errors as HTTP 200 with result "failed".
func fakeNetflow(t *testing.T) {
	var mu sync.Mutex
	enable, targets := "0", ""

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch r.URL.Path {
		case "/api/diagnostics/netflow/getconfig":
			selected := map[string]any{}
			for _, v := range strings.Split(targets, ",") {
				selected[v] = map[string]any{"value": v, "selected": 1}
			}
			none := map[string]any{"": map[string]any{"value": "", "selected": 1}}
			_ = json.NewEncoder(w).Encode(map[string]any{"netflow": map[string]any{
				"capture": map[string]any{
					"interfaces":  none,
					"egress_only": none,
					"version":     map[string]any{"v9": map[string]any{"value": "v9", "selected": 1}},
					"targets":     selected,
				},
				"collect":         map[string]any{"enable": enable},
				"activeTimeout":   "1800",
				"inactiveTimeout": "15",
			}})
		case "/api/diagnostics/netflow/setconfig":
			var body struct {
				Netflow struct {
					Capture struct{ Targets string }
					Collect struct{ Enable string }
				}
			}
			raw, _ := io.ReadAll(r.Body)
			if err := json.Unmarshal(raw, &body); err != nil {
				t.Errorf("bad setconfig body %s: %s", raw, err)
			}
			if strings.Contains(body.Netflow.Capture.Targets, "invalid") {
				_, _ = io.WriteString(w, `{"result":"failed","validations":{}}`)
				return
			}
			enable, targets = body.Netflow.Collect.Enable, body.Netflow.Capture.Targets
			list := slices.DeleteFunc(strings.Split(targets, ","), func(s string) bool { return s == "" })
			if enable == "1" && !slices.Contains(list, "127.0.0.1:2056") {
				targets = strings.Join(append(list, "127.0.0.1:2056"), ",")
			}
			_, _ = io.WriteString(w, `{"result":"saved"}`)
		case "/api/diagnostics/netflow/reconfigure":
			_, _ = io.WriteString(w, `{"status":"ok"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	t.Setenv("OPNSENSE_URI", srv.URL)
	t.Setenv("OPNSENSE_API_KEY", "key")
	t.Setenv("OPNSENSE_API_SECRET", "secret")
}

func TestUnitDiagnosticsNetflowResource(t *testing.T) {
	fakeNetflow(t)

	config := func(targets string) string {
		return `
resource "opnsense_diagnostics_netflow" "netflow" {
  enabled = true
  targets = ` + targets + `
}
`
	}
	const name = "opnsense_diagnostics_netflow.netflow"

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             config(`["10.0.0.10:2055"]`),
				ResourceName:       name,
				ImportState:        true,
				ImportStateId:      "netflow_settings",
				ImportStatePersist: true,
			},
			// The server-added local target must not show up as drift.
			{
				Config: config(`["10.0.0.10:2055"]`),
				Check:  resource.TestCheckResourceAttr(name, "targets.#", "1"),
			},
			// A local target the user lists explicitly is kept.
			{
				Config: config(`["10.0.0.10:2055", "127.0.0.1:2056"]`),
				Check:  resource.TestCheckResourceAttr(name, "targets.#", "2"),
			},
			{
				Config:      config(`["invalid"]`),
				ExpectError: regexp.MustCompile(`rejected\s+the\s+netflow\s+config`),
			},
		},
	})
}
