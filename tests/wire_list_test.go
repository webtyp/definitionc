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
}
