package generic

import "testing"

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
