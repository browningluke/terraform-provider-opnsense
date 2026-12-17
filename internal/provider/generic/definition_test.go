package generic

import (
	"context"
	"testing"

	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type testModel struct{}

// Each provider block (aliases included) configures its own resource and
// data source values, so factories must never hand out a shared instance.
func TestFactoriesReturnNewValues(t *testing.T) {
	d := Definition[struct{}, testModel]{ServiceName: "svc", TypeName: "thing"}

	if r := NewResource(d); r() == r() {
		t.Error("NewResource returned the same resource twice")
	}
	if r := NewSingletonResource(d); r() == r() {
		t.Error("NewSingletonResource returned the same resource twice")
	}
	if ds := NewDataSource(d); ds() == ds() {
		t.Error("NewDataSource returned the same data source twice")
	}
}

type secretModel struct {
	Id       types.String
	Name     types.String
	Password types.String
}

// readBack returns what the API stored and keeps write-only values from prior.
func TestReadBackMergesWriteOnly(t *testing.T) {
	r := &GenericResource[secretModel, secretModel]{Definition: Definition[secretModel, secretModel]{
		GetID: func(m *secretModel) types.String { return m.Id },
		SetID: func(m *secretModel, id types.String) { m.Id = id },
		Read: func(_ context.Context, _ opnsense.Client, id string) (*secretModel, error) {
			return &secretModel{Name: types.StringValue("normalised"), Password: types.StringValue("")}, nil
		},
		ToModel: func(o *secretModel) (*secretModel, error) { return o, nil },
		MergeWriteOnly: func(prior, read *secretModel) {
			read.Password = prior.Password
		},
	}}
	prior := &secretModel{Id: types.StringValue("uuid"), Name: types.StringValue("as typed"), Password: types.StringValue("s3cret")}

	got, err := readBack(context.Background(), nil, r.Definition, prior)
	if err != nil {
		t.Fatal(err)
	}
	if got.Id.ValueString() != "uuid" || got.Name.ValueString() != "normalised" || got.Password.ValueString() != "s3cret" {
		t.Errorf("readBack = %+v, want id uuid, the API's name and the prior password", got)
	}
}

func TestTypeName(t *testing.T) {
	if got := buildTerraformTypeName("opnsense", Definition[struct{}, testModel]{ServiceName: "cron", TypeName: "job"}); got != "opnsense_cron_job" {
		t.Errorf("got %q, want opnsense_cron_job", got)
	}
	if got := buildTerraformTypeName("opnsense", Definition[struct{}, testModel]{ServiceName: "route"}); got != "opnsense_route" {
		t.Errorf("got %q, want opnsense_route", got)
	}
}

// The framework only calls ConfigValidators on resources that implement it.
func TestSingletonRunsConfigValidators(t *testing.T) {
	if _, ok := NewSingletonResource(Definition[struct{}, testModel]{})().(resource.ResourceWithConfigValidators); !ok {
		t.Error("GenericSingletonResource does not implement ResourceWithConfigValidators")
	}
}
