package basetypesnippet

import "testing"

func TestVariableShadowing(t *testing.T) {
	a := 1
	isValid := 1
	if isValid == 1 {
		a := 2
		t.Logf("a: %v", a) // 2
	}
	t.Logf("a: %v", a) // 1
}
