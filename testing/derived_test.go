package testingsnippet

import "testing"

type BaseTest struct {
	SetupData string
}

func (b *BaseTest) Setup() {
	b.SetupData = "SetupData"
}

func (b *BaseTest) DoSomething() {
	b.SetupData = "DoSomething"
}

type DerivedTest struct {
	BaseTest
}

func TestDerived(t *testing.T) {
	d := &DerivedTest{}
	d.Setup()
	d.DoSomething()
	if d.SetupData != "DoSomething" {
		t.Errorf("SetupData is not DoSomething")
	}
}
