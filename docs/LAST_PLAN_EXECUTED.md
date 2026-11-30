---
PLAN: "feat: una entidad de solo lectura declarada en otro paquete (BROWSER_OUTPUT D21)"
---

> Lee `AGENTS.md` en la raíz antes de cualquier cambio.

# Entidad de solo lectura declarada en otro paquete

## Por qué

`auth/authority` está en el `script.js` del navegador solo porque el navegador necesita el tipo `Me` («quién soy»), y con él arrastra el código de servidor del paquete y su cadena `crypto/hmac` → `crypto/fips140` → `internal/godebug` → `internal/bisect` (2,6 % del gzip de `mjosefa-cms`). D21 mueve `MeModel` y `Me` a un paquete sin nada de servidor (`auth/me`). El módulo que responde la lectura sigue siendo `authority`, y hoy `definitionc` solo sabe registrar entidades declaradas en el mismo paquete, con la regla como método del tipo: `(&Me{}).Read(a, filter.(*Me), args, m)` (`module_gen.go:210`). Go no permite métodos sobre un tipo de otro paquete.

## Ecosystem search

- `definitionc`: `parseModule` acepta en `Definition.Entities` solo identificadores `XModel` (`module_parse.go:76`); `checkModule` exige que cada uno esté declarado en el mismo `definition.go` (`module_gen.go`). No hay resolución de paquetes importados (`buildAliasMap` solo resuelve alias de tipos del mismo directorio).
- Ningún módulo de webtyp ni de veltylabs lista una entidad de otro paquete. Decisión: **extender `definitionc`**.

## Design gate

1. **Prior art:** el mismo patrón que `model.Field{Ref: &otro.XModel}` usa para referirse a un modelo de otro paquete: se nombra la variable del modelo, con su paquete.
2. **Novice-name test:** el dev escribe `Entities: []model.Definition{UserModel, me.MeModel}` y la regla `func readMe(a crud.CurrentUser, filter *me.Me, args crud.ReadArgs, m *Module) (model.ModelSlice, error)` en `rule_me_read.go`, el mismo archivo y el mismo verbo de siempre, ahora como función.
3. **Complexity ledger:** +1 forma en `Entities` (un selector `pkg.XModel`), solo para entidades de solo lectura; +1 forma de regla (función `read<X>`). Una entidad guardada (con tabla) de otro paquete sigue prohibida con un error que lo dice.
4. **Dónde vive:** en `definitionc`, que es quien genera el registro; `crud` no cambia (`AddReadOnlyEntity` ya recibe cualquier `model.ModuleNaming`).
5. **Qué borra:** en `auth`, `authority/browser.go` completo y el `Me` de `authority/definition_gen.go`.

## Etapa 1 — leer una entidad de otro paquete

- `module_parse.go`, `parseModule`: un elemento de `Entities` puede ser `*ast.SelectorExpr` (`me.MeModel`): guarda `ModuleEntity{Name: "Me", Package: "me"}` (alias tal como está escrito). Las entidades locales quedan `ModuleEntity{Name: "Patient"}`. `ModuleInfo.Entities` pasa a `[]ModuleEntity`.
- La ruta de import del alias sale de los imports de `definition.go`; el directorio, de `go list -f {{.Dir}} <ruta>` ejecutado en el directorio de `definition.go` (respeta `replace` y la caché de módulos). Luego `parseDefinitionsInFile(<dir>/definition.go)` da su `StructInfo`.
- Errores literales (constantes en `errors.go`):
  - `Definition.Entities lists %s.%sModel, but %s declares no model.Definition named %sModel`
  - `Definition.Entities lists %s.%sModel from another package: only a read-only entity (Allow: model.Read, no table) can be declared outside the module`
  - `Definition.Entities lists %s.%sModel, but definition.go imports no package named %s`

## Etapa 2 — generar el registro

- `renderReport` para una entidad de otro paquete:
```go
reg.AddReadOnlyEntity(&me.Me{}, func() model.Model { return &me.Me{} }, func(a crud.CurrentUser, args crud.ReadArgs, filter model.Model) (model.ModelSlice, error) {
	return readMe(a, filter.(*me.Me), args, m)
})
```
- `moduleImports` agrega la ruta del paquete (con su alias si difiere del último elemento).
- El esqueleto de la regla (`rule_me_read.go`, si no existe) es una función:
```go
// readMe answers a read of me.Me (declared in webtyp.com/auth/me): the rows the caller may see.
func readMe(a crud.CurrentUser, filter *me.Me, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {
	return nil, crud.ErrRuleNotWritten
}
```
  (mismo cuerpo y mismo error que el esqueleto de un `Read` local; solo cambia la firma).
- El `definition_gen.go` del módulo no genera tipo, codec ni `Allow` para la entidad externa: los genera su propio paquete.

## Etapa 3 — pruebas (`tests/`)

Un módulo temporal con `go.mod` propio, dos paquetes (`shop` con `var Definition` y `shop/view` con `ViewModel`, `Allow: model.Read`, sin tabla):

| Test | Regla |
|---|---|
| `TestModule_ExternalReport` | `Entities: []model.Definition{VisitModel, view.ViewModel}` genera `reg.AddReadOnlyEntity(&view.View{}, …)` con `readView(a, filter.(*view.View), args, m)`, importa el paquete y no genera el tipo `View`; el archivo generado se analiza como Go válido |
| `TestModule_ExternalReportSkeleton` | sin `rule_view_read.go`, se escribe la función `readView` y compila |
| `TestModule_ExternalStoredRefused` | una entidad externa con tabla devuelve el segundo error, literal |
| `TestModule_ExternalUnknownModel` | `view.OtherModel` inexistente devuelve el primer error |
| `TestModule_ExternalUnimportedPackage` | `foo.ViewModel` sin import de `foo` devuelve el tercer error |

Fila de cada test en `docs/TESTS.md`.

## Etapa 4 — documentación

`README.md`: en la sección del módulo, un párrafo con `Entities: []model.Definition{UserModel, me.MeModel}` y la regla como función. `docs/ARCHITECTURE.md`: la regla de dónde vive una entidad de solo lectura compartida.

| Etapa | Archivos |
|---|---|
| 1 | `module_parse.go`, `module_gen.go`, `generator.go` (`ModuleInfo`), `errors.go` |
| 2 | `module_gen.go`, `rule_skeleton.go` |
| 3 | `tests/module_external_test.go`, `docs/TESTS.md` |
| 4 | `README.md`, `docs/ARCHITECTURE.md` |
