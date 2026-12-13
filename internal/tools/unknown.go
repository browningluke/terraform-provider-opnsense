package tools

import (
	"reflect"

	"github.com/hashicorp/terraform-plugin-framework/attr"
)

// HasUnknown reports whether any attribute field of model (a pointer to a
// resource model struct) is unknown.
func HasUnknown(model any) bool {
	v := reflect.ValueOf(model).Elem()
	for i := range v.NumField() {
		if !v.Field(i).CanInterface() {
			continue
		}
		if a, ok := v.Field(i).Interface().(attr.Value); ok && a.IsUnknown() {
			return true
		}
	}
	return false
}

// ResolveUnknown copies into plan every attribute field that is unknown there
// from the same field of remote, a model read back from OPNsense after a write.
// Both must be pointers to the same struct type.
//
// Use it for Optional+Computed attributes without a schema default, which keep
// their value from state: on create, or before the first refresh, their planned
// value is unknown, and OPNsense decides it.
func ResolveUnknown(plan, remote any) {
	p := reflect.ValueOf(plan).Elem()
	r := reflect.ValueOf(remote).Elem()
	for i := range p.NumField() {
		if !p.Field(i).CanInterface() {
			continue
		}
		if a, ok := p.Field(i).Interface().(attr.Value); ok && a.IsUnknown() {
			p.Field(i).Set(r.Field(i))
		}
	}
}
