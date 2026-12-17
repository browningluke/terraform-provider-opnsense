package generic

import (
	"context"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// NewResource, NewDataSource and NewSingletonResource return framework
// factories. Each call builds a new value, as the framework expects: one
// shared instance would carry the client of whichever provider block
// configured it last when a configuration uses provider aliases.
func NewResource[O any, T any](d Definition[O, T]) func() resource.Resource {
	return func() resource.Resource { return &GenericResource[O, T]{Definition: d} }
}

func NewDataSource[O any, T any](d Definition[O, T]) func() datasource.DataSource {
	return func() datasource.DataSource { return &GenericDataSource[O, T]{Definition: d} }
}

func NewSingletonResource[O any, T any](d Definition[O, T]) func() resource.Resource {
	return func() resource.Resource { return &GenericSingletonResource[O, T]{Definition: d} }
}

type Definition[OpnSenseType any, TerraformSchema any] struct {
	ServiceName string
	TypeName    string

	ResourceSchema   schema.Schema
	DataSourceSchema dschema.Schema

	// Singletons: GetID must return the fixed ID and ignore its argument,
	// which is nil for import hints and empty in a data source config.
	GetID func(*TerraformSchema) types.String
	SetID func(*TerraformSchema, types.String)

	FromModel func(*TerraformSchema) (*OpnSenseType, error)
	ToModel   func(*OpnSenseType) (*TerraformSchema, error)

	Create           func(context.Context, opnsense.Client, *OpnSenseType) (string, error)
	Read             func(context.Context, opnsense.Client, string) (*OpnSenseType, error)
	Update           func(context.Context, opnsense.Client, string, *OpnSenseType) error
	Delete           func(context.Context, opnsense.Client, string) error
	ConfigValidators func(context.Context) []resource.ConfigValidator
	UpgradeState     func(context.Context) map[int64]resource.StateUpgrader
	ImportState      func(context.Context, resource.ImportStateRequest, *resource.ImportStateResponse)

	// MergeWriteOnly copies values the API does not return (passwords,
	// keys, fields left unmanaged) from prior into the model read back.
	MergeWriteOnly func(prior, read *TerraformSchema)

	CreateHook func(context.Context, opnsense.Client, *TerraformSchema, string) error
	ReadHook   func(context.Context, opnsense.Client, *TerraformSchema) error
	UpdateHook func(context.Context, opnsense.Client, *TerraformSchema) error
	DeleteHook func(context.Context, opnsense.Client, *TerraformSchema) error

	// Reconfigure applies saved settings. Use the client's status-checking
	// Client().ReconfigureService: generated *Reconfigure calls ignore a
	// "failed" status.
	Reconfigure func(context.Context, opnsense.Client) error
}
