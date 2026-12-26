package interfaces_test

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/interfaces"
	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const tapRes = "opnsense_interfaces_tap.test"

func TestAccInterfacesTap(t *testing.T) {
	var device string
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.MinVersionPreCheck(t, "26.7.9") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		CheckDestroy:             func(*terraform.State) error { return testAccCheckTapDevice(device, false) },
		Steps: []resource.TestStep{
			{
				Config: testAccInterfacesTapConfig("tf-acc first"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(tapRes, "description", "tf-acc first"),
					resource.TestMatchResourceAttr(tapRes, "device", regexp.MustCompile(`^tap0[0-9]+$`)),
					resource.TestCheckResourceAttrPair("data.opnsense_interfaces_tap.test", "id", tapRes, "id"),
					resource.TestCheckResourceAttrPair("data.opnsense_interfaces_tap.test", "description", tapRes, "description"),
					resource.TestCheckResourceAttrPair("data.opnsense_interfaces_tap.test", "device", tapRes, "device"),
					func(s *terraform.State) error {
						device = s.RootModule().Resources[tapRes].Primary.Attributes["device"]
						return testAccCheckTapDevice(device, true)
					},
				),
			},
			{ResourceName: tapRes, ImportState: true, ImportStateVerify: true},
			{
				Config: testAccInterfacesTapConfig("tf-acc second"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(tapRes, "description", "tf-acc second"),
					resource.TestCheckResourceAttrPair("data.opnsense_interfaces_tap.test", "description", tapRes, "description"),
					func(s *terraform.State) error {
						if got := s.RootModule().Resources[tapRes].Primary.Attributes["device"]; got != device {
							return fmt.Errorf("device changed on update: %q -> %q", device, got)
						}
						return testAccCheckTapDevice(device, true)
					},
				),
			},
			{
				Config:      `data "opnsense_interfaces_tap" "missing" { id = "00000000-0000-0000-0000-000000000000" }`,
				ExpectError: regexp.MustCompile(`(?i)unable\s+to\s+read|not\s+found`),
			},
		},
	})
}

// testAccCheckTapDevice reads interfaces/overview to prove the device exists
// on the firewall after apply and is gone after destroy.
func testAccCheckTapDevice(device string, want bool) error {
	if device == "" {
		return fmt.Errorf("no TAP device name recorded")
	}
	c := &interfaces.Controller{Api: api.NewClient(api.Options{
		Uri:           os.Getenv("OPNSENSE_URI"),
		APIKey:        os.Getenv("OPNSENSE_API_KEY"),
		APISecret:     os.Getenv("OPNSENSE_API_SECRET"),
		AllowInsecure: true,
		MaxRetries:    4,
		MinBackoff:    1,
		MaxBackoff:    30,
	})}
	info, err := c.OverviewGet(context.Background())
	if err != nil {
		return err
	}
	found := false
	for _, row := range info.Rows {
		found = found || row.Device == device
	}
	if found != want {
		return fmt.Errorf("device %s present = %t, want %t", device, found, want)
	}
	return nil
}

func testAccInterfacesTapConfig(desc string) string {
	return fmt.Sprintf(`
resource "opnsense_interfaces_tap" "test" {
  description = %[1]q
}

data "opnsense_interfaces_tap" "test" {
  id = opnsense_interfaces_tap.test.id
}
`, desc)
}
