package tests

import (
	"strings"
	"testing"
)

// A pure wire model the package keeps to itself (unexported, no action) gets no List: no crud entity and no other
// package can use one, and its dead code failed the lint of every consumer (mcp). An exported wire model keeps it.
func TestWireList_OnlyForModelsSomeoneCanList(t *testing.T) {
	src := `package mod

import "webtyp.com/model"

var envelopeModel = model.Definition{
	Name: "envelope",
	Wire: true,
	Fields: model.Fields{{Name: "id", Type: model.Text()}},
}

var ResultModel = model.Definition{
	Name: "result",
	Wire: true,
	Fields: model.Fields{{Name: "text", Type: model.Text()}},
}
`
	dir, err := generate(t, src)
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	got := read(t, dir, "definition_gen.go")
	if strings.Contains(got, "type envelopeList") {
		t.Errorf("an unexported pure wire model got a List nobody can use:\n%s", got)
	}
	if !strings.Contains(got, "type ResultList") {
		t.Errorf("an exported wire model lost its List:\n%s", got)
	}
	if strings.Contains(got, "func (*ResultList) Allow()") || strings.Contains(got, "func (*Result) Allow()") {
		t.Errorf("a pure wire model without Allow must not get Allow():\n%s", got)
	}
}

func TestWireList_ReadModelIsListable(t *testing.T) {
	src := `package mod

import "webtyp.com/model"

var ChoiceModel = model.Definition{
	Name:  "choice",
	Wire:  true,
	Allow: model.Read,
	Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}},
		{Name: "name", Type: model.Text(), Item: model.ItemLabel},
	},
}
`
	dir, err := generate(t, src)
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	got := read(t, dir, "definition_gen.go")
	if !strings.Contains(got, "func (*ChoiceList) Allow() model.Action") {
		t.Errorf("a wire model with Allow must get (*ChoiceList).Allow():\n%s", got)
	}
	if !strings.Contains(got, "func (*Choice) Allow() model.Action") {
		t.Errorf("a wire model with Allow must get (*Choice).Allow():\n%s", got)
	}
}
