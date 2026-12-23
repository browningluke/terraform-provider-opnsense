package acmeclient

import (
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func idAttribute(what string) schema.StringAttribute {
	return schema.StringAttribute{Computed: true, MarkdownDescription: "UUID of the " + what + ".",
		PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}
}

func optString(desc, def string, v ...validator.String) schema.StringAttribute {
	return schema.StringAttribute{MarkdownDescription: desc + " Defaults to `\"" + def + "\"`.", Optional: true, Computed: true,
		Default: stringdefault.StaticString(def), Validators: v}
}

func optBool(desc string, def bool) schema.BoolAttribute {
	return schema.BoolAttribute{MarkdownDescription: desc + " Defaults to `" + strconv.FormatBool(def) + "`.", Optional: true, Computed: true,
		Default: booldefault.StaticBool(def)}
}

func optInt(desc string, def int64) schema.Int64Attribute {
	return schema.Int64Attribute{MarkdownDescription: desc + " Defaults to `" + strconv.FormatInt(def, 10) + "`.", Optional: true, Computed: true,
		Default: int64default.StaticInt64(def)}
}

func optSet(desc string) schema.SetAttribute {
	return schema.SetAttribute{MarkdownDescription: desc + " Defaults to `[]`.", ElementType: types.StringType, Optional: true, Computed: true,
		Default: setdefault.StaticValue(types.SetValueMust(types.StringType, []attr.Value{}))}
}

func sensitive(a schema.StringAttribute) schema.StringAttribute {
	a.Sensitive = true
	return a
}

func computedString(desc string) schema.StringAttribute {
	return schema.StringAttribute{MarkdownDescription: desc, Computed: true}
}

func computedInt(desc string) schema.Int64Attribute {
	return schema.Int64Attribute{MarkdownDescription: desc, Computed: true}
}

// Settings attributes: unset keeps the firewall's current value.

func keepBool(desc string) schema.BoolAttribute {
	return schema.BoolAttribute{MarkdownDescription: desc + " Unset keeps the current value.", Optional: true, Computed: true,
		PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}}
}

func keepInt(desc string) schema.Int64Attribute {
	return schema.Int64Attribute{MarkdownDescription: desc + " Unset keeps the current value.", Optional: true, Computed: true,
		PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}}
}

func keepString(desc string, v ...validator.String) schema.StringAttribute {
	return schema.StringAttribute{MarkdownDescription: desc + " Unset keeps the current value.", Optional: true, Computed: true,
		PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}, Validators: v}
}

// parametersAttribute holds the fields specific to one DNS API or automation
// type, keyed by their OPNsense field name. The model has a few hundred of
// them, which would make poor top-level attributes.
func parametersAttribute(desc string) schema.MapAttribute {
	return schema.MapAttribute{
		MarkdownDescription: desc + " Fields that are not listed are cleared. An object created in the GUI also holds the defaults OPNsense fills in for the other types, so after importing one, the first apply clears those. Defaults to `{}`.",
		ElementType:         types.StringType,
		Optional:            true,
		Computed:            true,
		Sensitive:           true,
		Default:             mapdefault.StaticValue(types.MapValueMust(types.StringType, map[string]attr.Value{})),
	}
}

// jsonKey is the OPNsense field name of a struct field.
func jsonKey(f reflect.StructField) string {
	return strings.Split(f.Tag.Get("json"), ",")[0]
}

// setParameters writes m into the string fields of *v whose key isParam accepts
// and clears the others, so a key removed from the map is removed in OPNsense.
func setParameters(m types.Map, v any, isParam func(string) bool) error {
	params := map[string]string{}
	for k, e := range m.Elements() {
		params[k] = e.(types.String).ValueString()
	}
	rv := reflect.ValueOf(v).Elem()
	for i := 0; i < rv.NumField(); i++ {
		k := jsonKey(rv.Type().Field(i))
		if !isParam(k) || rv.Field(i).Kind() != reflect.String {
			continue
		}
		rv.Field(i).SetString(params[k])
		delete(params, k)
	}
	if len(params) > 0 {
		keys := make([]string, 0, len(params))
		for k := range params {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		return fmt.Errorf("unknown parameters: %s", strings.Join(keys, ", "))
	}
	return nil
}

// getParameters returns the non-empty string fields of v whose key isParam accepts.
func getParameters(v any, isParam func(string) bool) types.Map {
	out := map[string]attr.Value{}
	rv := reflect.ValueOf(v).Elem()
	for i := 0; i < rv.NumField(); i++ {
		k := jsonKey(rv.Type().Field(i))
		if isParam(k) && rv.Field(i).Kind() == reflect.String && rv.Field(i).String() != "" {
			out[k] = types.StringValue(rv.Field(i).String())
		}
	}
	return types.MapValueMust(types.StringType, out)
}
