package interfaces_test

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	laggRes = "opnsense_interfaces_lagg.test"
	laggDS  = "data.opnsense_interfaces_lagg.test"
)

var laggAttrs = []string{
	"id", "device", "members.#", "primary_member", "protocol", "lacp_fast_timeout",
	"use_flowid", "hash_layers.#", "lacp_strict", "mtu", "description",
}

func TestAccInterfacesLagg(t *testing.T) {
	var device string
	pairs := func() resource.TestCheckFunc {
		var c []resource.TestCheckFunc
		for _, a := range laggAttrs {
			c = append(c, resource.TestCheckResourceAttrPair(laggDS, a, laggRes, a))
		}
		return resource.ComposeAggregateTestCheckFunc(c...)
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccLaggPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             func(*terraform.State) error { return testAccCheckLaggGone(device) },
		Steps: []resource.TestStep{
			{
				Config: testAccInterfacesLaggConfig(`
  protocol       = "failover"
  primary_member = "vtnet2"
  use_flowid     = true
  lacp_strict    = false
  hash_layers    = ["l2", "l3"]
  mtu            = 1400
  description    = "tf-acc lagg"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr(laggRes, "device", regexp.MustCompile(`^lagg[0-9]+$`)),
					resource.TestCheckTypeSetElemAttr(laggRes, "members.*", "vtnet1"),
					resource.TestCheckTypeSetElemAttr(laggRes, "members.*", "vtnet2"),
					resource.TestCheckResourceAttr(laggRes, "protocol", "failover"),
					resource.TestCheckResourceAttr(laggRes, "primary_member", "vtnet2"),
					resource.TestCheckResourceAttr(laggRes, "lacp_fast_timeout", "false"),
					resource.TestCheckResourceAttr(laggRes, "use_flowid", "true"),
					resource.TestCheckResourceAttr(laggRes, "lacp_strict", "false"),
					resource.TestCheckTypeSetElemAttr(laggRes, "hash_layers.*", "l2"),
					resource.TestCheckTypeSetElemAttr(laggRes, "hash_layers.*", "l3"),
					resource.TestCheckResourceAttr(laggRes, "mtu", "1400"),
					resource.TestCheckResourceAttr(laggRes, "description", "tf-acc lagg"),
					pairs(),
					func(s *terraform.State) error {
						device = s.RootModule().Resources[laggRes].Primary.Attributes["device"]
						return testAccCheckLaggLive(device, "failover", "vtnet2")
					},
				),
			},
			{ResourceName: laggRes, ImportState: true, ImportStateVerify: true},
			{
				Config: testAccInterfacesLaggConfig(`
  protocol          = "lacp"
  lacp_fast_timeout = true
  use_flowid        = false
  lacp_strict       = true
  hash_layers       = ["l3", "l4"]
  mtu               = 1500
  description       = "tf-acc lagg updated"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(laggRes, "protocol", "lacp"),
					resource.TestCheckResourceAttr(laggRes, "primary_member", ""),
					resource.TestCheckResourceAttr(laggRes, "lacp_fast_timeout", "true"),
					resource.TestCheckResourceAttr(laggRes, "use_flowid", "false"),
					resource.TestCheckResourceAttr(laggRes, "lacp_strict", "true"),
					resource.TestCheckTypeSetElemAttr(laggRes, "hash_layers.*", "l4"),
					resource.TestCheckResourceAttr(laggRes, "mtu", "1500"),
					resource.TestCheckResourceAttr(laggRes, "description", "tf-acc lagg updated"),
					pairs(),
					func(s *terraform.State) error {
						if got := s.RootModule().Resources[laggRes].Primary.Attributes["device"]; got != device {
							return fmt.Errorf("device changed on update: %q -> %q", device, got)
						}
						return testAccCheckLaggLive(device, "lacp", "")
					},
				),
			},
			{
				Config:      `data "opnsense_interfaces_lagg" "missing" { id = "00000000-0000-0000-0000-000000000000" }`,
				ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
			},
		},
	})
}

// TestAccInterfacesLagg_minimal omits every optional attribute, so their
// defaults and null handling must round-trip without a diff.
func TestAccInterfacesLagg_minimal(t *testing.T) {
	var device string
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccLaggPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             func(*terraform.State) error { return testAccCheckLaggGone(device) },
		Steps: []resource.TestStep{
			{
				Config: testAccInterfacesLaggConfig(""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(laggRes, "members.#", "2"),
					resource.TestCheckResourceAttr(laggRes, "protocol", "lacp"),
					resource.TestCheckResourceAttr(laggRes, "primary_member", ""),
					resource.TestCheckResourceAttr(laggRes, "lacp_fast_timeout", "false"),
					resource.TestCheckNoResourceAttr(laggRes, "use_flowid"),
					resource.TestCheckNoResourceAttr(laggRes, "lacp_strict"),
					resource.TestCheckResourceAttr(laggRes, "hash_layers.#", "0"),
					resource.TestCheckNoResourceAttr(laggRes, "mtu"),
					resource.TestCheckResourceAttr(laggRes, "description", ""),
					func(s *terraform.State) error {
						device = s.RootModule().Resources[laggRes].Primary.Attributes["device"]
						return testAccCheckLaggLive(device, "lacp", "")
					},
				),
			},
			{ResourceName: laggRes, ImportState: true, ImportStateVerify: true},
		},
	})
}

// laggAPIGet GETs /api/<path> from the test firewall. The client has no call
// for the blank member form or the laggport map, so the checks read raw JSON.
func laggAPIGet(path string, out any) error {
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(os.Getenv("OPNSENSE_URI"), "/")+"/api/"+path, nil)
	if err != nil {
		return err
	}
	req.SetBasicAuth(os.Getenv("OPNSENSE_API_KEY"), os.Getenv("OPNSENSE_API_SECRET"))
	hc := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}} //nolint:gosec // disposable test VM
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: %s", path, resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// testAccLaggPreCheck skips when the firewall has no spare vtnet1/vtnet2 to
// aggregate (CI's test VM has them; a single-NIC box does not).
func testAccLaggPreCheck(t *testing.T) {
	acctest.AccPreCheck(t)
	var form struct {
		Lagg struct {
			Members map[string]json.RawMessage `json:"members"`
		} `json:"lagg"`
	}
	if err := laggAPIGet("interfaces/lagg_settings/get_item", &form); err != nil {
		t.Fatalf("reading LAGG member options: %v", err)
	}
	for _, nic := range []string{"vtnet1", "vtnet2"} {
		if _, ok := form.Lagg.Members[nic]; !ok {
			t.Skipf("%s is not offered as a LAGG member; this test needs two spare NICs vtnet1 and vtnet2", nic)
		}
	}
}

type laggInfo struct {
	Device    string `json:"device"`
	LaggProto string `json:"laggproto"`
	LaggPort  map[string]struct {
		Flags []string `json:"flags"`
	} `json:"laggport"`
}

func laggOverview(device string) (*laggInfo, error) {
	if device == "" {
		return nil, fmt.Errorf("no LAGG device name recorded")
	}
	var info struct {
		Rows []laggInfo `json:"rows"`
	}
	if err := laggAPIGet("interfaces/overview/interfaces_info", &info); err != nil {
		return nil, err
	}
	for _, r := range info.Rows {
		if r.Device == device {
			return &r, nil
		}
	}
	return nil, nil
}

// testAccCheckLaggLive proves the device exists on the firewall with both
// members and the protocol, and that primary (if set) is the master port.
func testAccCheckLaggLive(device, proto, primary string) error {
	r, err := laggOverview(device)
	if err != nil {
		return err
	}
	if r == nil {
		return fmt.Errorf("LAGG device %s not found in interfaces overview", device)
	}
	if r.LaggProto != proto {
		return fmt.Errorf("%s laggproto = %q, want %q", device, r.LaggProto, proto)
	}
	var ports []string
	for p := range r.LaggPort {
		ports = append(ports, p)
	}
	sort.Strings(ports)
	if !slices.Equal(ports, []string{"vtnet1", "vtnet2"}) {
		return fmt.Errorf("%s ports = %v, want [vtnet1 vtnet2]", device, ports)
	}
	if primary != "" && !slices.Contains(r.LaggPort[primary].Flags, "master") {
		return fmt.Errorf("%s port %s flags = %v, want master", device, primary, r.LaggPort[primary].Flags)
	}
	return nil
}

func testAccCheckLaggGone(device string) error {
	r, err := laggOverview(device)
	if err != nil {
		return err
	}
	if r != nil {
		return fmt.Errorf("LAGG device %s still exists after destroy", device)
	}
	return nil
}

func testAccInterfacesLaggConfig(extra string) string {
	return fmt.Sprintf(`
resource "opnsense_interfaces_lagg" "test" {
  members = ["vtnet1", "vtnet2"]
%s}

data "opnsense_interfaces_lagg" "test" {
  id = opnsense_interfaces_lagg.test.id
}
`, extra)
}
