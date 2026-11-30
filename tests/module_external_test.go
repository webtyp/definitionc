package tests

import (
	"strings"
	"testing"
)

// viewDefinition is a package view (example.com/mod/view) that declares a read-only entity: no table, Allow: model.Read.
const viewDefinition = `package view

import "webtyp.com/model"

var ViewModel = model.Definition{
	Name:  "view",
	Allow: model.Read,
	Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "status", Type: model.Text()},
	},
}
`

// externalModule is a definition.go whose module has its own VisitModel and lists entities, which name
// view.ViewModel of example.com/mod/view.
func externalModule(entities string) string {
	return "package mod\n\nimport (\n\t\"example.com/mod/view\"\n\t\"webtyp.com/model\"\n)\n\n" +
		"var _ = view.ViewModel\n\n" +
		"var Definition = model.ModuleDefinition{Name: \"shop\", Entities: []model.Definition{VisitModel, " + entities + "}}\n\n" + visitModel
}

func TestModule_ExternalReport(t *testing.T) {
	got := moduleOutput(t, externalModule("view.ViewModel"), file{"view/definition.go", viewDefinition})
	wantContains(t, got,
		`"example.com/mod/view"`,
		`reg.AddReadOnlyEntity(&view.View{}, func() model.Model { return &view.View{} }, func(a crud.CurrentUser, args crud.ReadArgs, filter model.Model) (model.ModelSlice, error) {`,
		`return readView(a, filter.(*view.View), args, m)`,
	)
	if strings.Contains(got, "type View struct") {
		t.Errorf("the module generated the type of an entity of another package; its own package generates it:\n%s", got)
	}
}

func TestModule_ExternalReportSkeleton(t *testing.T) {
	dir, err := generate(t, externalModule("view.ViewModel"), file{"module.go", moduleType}, file{"view/definition.go", viewDefinition})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	got := squash(read(t, dir, "rule_view_read.go"))
	for _, want := range []string{
		`package mod`,
		`view "example.com/mod/view"`,
		`func readView(a crud.CurrentUser, filter *view.View, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("rule_view_read.go does not contain %q:\n%s", want, got)
		}
	}
}

func TestModule_ExternalStoredRefused(t *testing.T) {
	stored := strings.Replace(viewDefinition, `{Name: "status", Type: model.Text()},`, `{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}},`, 1)
	stored = strings.Replace(stored, "Allow: model.Read,", "Allow: model.Create | model.Read,", 1)
	stored = strings.Replace(stored, "Rules: model.Rules{Read: model.AddMyBusinessRule},", "Rules: model.Rules{Create: model.HaveNoBusinessRule, Read: model.HaveNoBusinessRule},", 1)
	_, err := generate(t, externalModule("view.ViewModel"), file{"module.go", moduleType}, file{"view/definition.go", stored})
	want := "Definition.Entities lists view.ViewModel from another package: only a read-only entity (Allow: model.Read, no table) can be declared outside the module"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("want error %q, got %v", want, err)
	}
}

func TestModule_ExternalUnknownModel(t *testing.T) {
	src := strings.Replace(externalModule("view.OtherModel"), "var _ = view.ViewModel", "var _ = view.OtherModel", 1)
	_, err := generate(t, src, file{"module.go", moduleType}, file{"view/definition.go", viewDefinition})
	want := "Definition.Entities lists view.OtherModel, but example.com/mod/view declares no model.Definition named OtherModel"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("want error %q, got %v", want, err)
	}
}

func TestModule_ExternalUnimportedPackage(t *testing.T) {
	src := "package mod\n\nimport \"webtyp.com/model\"\n\nvar Definition = model.ModuleDefinition{Name: \"shop\", Entities: []model.Definition{VisitModel, foo.ViewModel}}\n\n" + visitModel
	_, err := generate(t, src, file{"module.go", moduleType})
	want := "Definition.Entities lists foo.ViewModel, but definition.go imports no package named foo"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("want error %q, got %v", want, err)
	}
}
