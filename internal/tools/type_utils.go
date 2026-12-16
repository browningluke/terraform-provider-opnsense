package tools

import (
	"context"
	"encoding/base64"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"strconv"
	"strings"
)

// Ints

func Int64ToString(i int64) string {
	return fmt.Sprintf("%d", i)
}

func StringToInt64(s string) int64 {
	i, err := strconv.ParseInt(s, 10, 64)
	if err == nil {
		return i
	}
	return -1
}

func StringToInt64Null(s string) types.Int64 {
	i, err := strconv.ParseInt(s, 10, 64)
	if err == nil {
		return types.Int64Value(i)
	}
	return types.Int64Null()
}

func Int64ToStringNegative(i int64) string {
	s := fmt.Sprintf("%d", i)
	if i == -1 {
		s = ""
	}
	return s
}

// Floats

func Float64ToString(i float64) string {
	return fmt.Sprintf("%f", i)
}

func Float64ToStringNegative(i float64) string {
	s := fmt.Sprintf("%f", i)
	if i == -1 {
		s = ""
	}
	return s
}

func StringToFloat64(s string) float64 {
	i, err := strconv.ParseFloat(s, 64)
	if err == nil {
		return i
	}
	return -1
}

// Bools

func BoolToString(b bool) string {
	if b {
		return "1"
	} else {
		return "0"
	}
}

func StringToBool(s string) bool {
	return s == "1"
}

// Strings

// Base64Decode decodes a base64-encoded string returned by the OPNsense API
// into its raw form. Empty input decodes to empty output rather than an error.
func Base64Decode(s string) (string, error) {
	if s == "" {
		return "", nil
	}
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func StringOrNull(s string) types.String {
	if s != "" {
		return types.StringValue(s)
	} else {
		return types.StringNull()
	}
}

// Sets

func EmptySetValue(t attr.Type) types.Set {
	sv, _ := types.SetValue(t, []attr.Value{})
	return sv
}

func StringSliceToSet(s []string) basetypes.SetValue {
	seen := make(map[string]struct{})
	var list []attr.Value
	for _, i := range s {
		// OPNsense API always returns empty string in list of content, skip it.
		if i == "" {
			continue
		}
		if _, ok := seen[i]; ok {
			continue
		}
		seen[i] = struct{}{}
		list = append(list, basetypes.NewStringValue(i))
	}
	typeList, _ := types.SetValue(types.StringType, list)

	return typeList
}

func SetToString(set types.Set, delim string) string {
	var strList []string
	set.ElementsAs(context.Background(), &strList, false)
	return strings.Join(strList, delim)
}

func SetToStringSlice(set types.Set) []string {
	var list []string
	set.ElementsAs(context.Background(), &list, false)
	return list
}

func EmptyListValue(t attr.Type) types.List {
	lv, _ := types.ListValue(t, []attr.Value{})
	return lv
}

// StringSliceToList keeps the order of s, unlike StringSliceToSet, and skips OPNsense's empty placeholder.
func StringSliceToList(s []string) basetypes.ListValue {
	list := []attr.Value{}
	for _, i := range s {
		if i != "" {
			list = append(list, basetypes.NewStringValue(i))
		}
	}
	lv, _ := types.ListValue(types.StringType, list)
	return lv
}

func ListToStringSlice(list types.List) []string {
	var out []string
	list.ElementsAs(context.Background(), &out, false)
	return out
}
