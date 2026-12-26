package bind

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/bind"
)

func TestRequirePrimary(t *testing.T) {
	for typ, wantErr := range map[string]bool{"primary": false, "": false, "secondary": true, "forward": true} {
		if err := requirePrimary(&bind.PrimaryDomain{Type: api.SelectedMap(typ)}); (err != nil) != wantErr {
			t.Errorf("type %q: err = %v, want error %t", typ, err, wantErr)
		}
	}
}
