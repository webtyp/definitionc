package tests

import (
	"strings"
	"testing"
)

func TestIndexes_GeneratesIndexesMethod(t *testing.T) {
	src := modelOnly(`var ClientModel = model.Definition{
	Name: "client",
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}},
		{Name: "tenant_id", Type: model.Text()},
		{Name: "rut", Type: model.Text()},
	},
	Indexes: []model.Index{{Fields: []string{"tenant_id", "rut"}, Unique: true}},
}
`)
	dir, err := generate(t, src)
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	got := squash(read(t, dir, "definition_gen.go"))
	if !strings.Contains(got, `func (*Client) Indexes() []model.Index { return ClientModel.Indexes }`) {
		t.Errorf("Indexes() method was not generated:\n%s", got)
	}
}

func TestIndexes_RejectsInvalidIndex(t *testing.T) {
	src := modelOnly(`var ClientModel = model.Definition{
	Name: "client",
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}},
	},
	Indexes: []model.Index{{Fields: []string{"missing"}}},
}
`)
	_, err := generate(t, src)
	if err == nil || !strings.Contains(err.Error(), "client.missing") {
		t.Fatalf("expected error mentioning client.missing, got %v", err)
	}
}
