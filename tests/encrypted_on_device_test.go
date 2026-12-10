package tests

import (
	"strings"
	"testing"
)

func TestEncryptedOnDevice_IsCopiedToTheGeneratedSchema(t *testing.T) {
	// An excluded field makes definitionc write the field literals of Schema(), where the flag must appear.
	src := modelOnly(`var NoteModel = model.Definition{
	Name: "note",
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}},
		{Name: "secret_note", Type: model.Text(), DB: &model.FieldDB{EncryptedOnDevice: true}},
		{Name: "draft", Type: model.Text(), Exclude: true},
	},
}
`)
	dir, err := generate(t, src)
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	got := squash(read(t, dir, "definition_gen.go"))
	if !strings.Contains(got, `{Name: "secret_note", Type: model.Text(), DB: &model.FieldDB{EncryptedOnDevice: true}},`) {
		t.Errorf("the EncryptedOnDevice flag was not written to the generated schema:\n%s", got)
	}
}
