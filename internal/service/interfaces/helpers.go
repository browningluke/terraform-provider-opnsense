package interfaces

import "github.com/hashicorp/terraform-plugin-framework/types"

// stringOrDefault returns def when the API leaves a required option empty, so
// Optional+Computed attributes with a default never read back as "".
func stringOrDefault(s, def string) types.String {
	if s == "" {
		return types.StringValue(def)
	}
	return types.StringValue(s)
}
