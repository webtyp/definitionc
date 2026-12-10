---
PLAN: "refactor: the generated model no longer imports orm — definitionc stops writing ReadOne<T>/ReadAll<T>; orm reads into the generated list (qb.ReadList)"
EXECUTOR: local
REVIEWER: none
---

> Read AGENTS.md at the repo root before any change.
> **Local execution:** when the delivery check passes, mark D90 🟢 local in `webtyp/docs/ARCHITECTURE_MASTER_PLAN.md`
> and in the F4 row of `veltylabs/mjosefa-cms/docs/OFFLINE_FIRST_MASTER_PLAN.md`, then go back to
> `webtyp/crud/docs/PLAN_VERSIONS.md` Stage 3. Never push, tag or publish. Keep the local work of other waves
> (`crud`, `definitionc`: the `KeepVersions` changes of F4·2 Stages 1–2; `appointment_booking`, `mjosefa-cms`…).
> Never pause to ask. A `gotest` failure this plan did not cause (the master's «Trabajo local» names the repos that
> already fail for another wave) is written in the master's Bloqueos, not fixed here. Never run `git stash`,
> `git reset`, `git restore` or `git checkout -- <file>`.

# definitionc + orm + their callers — the generated model depends only on `model` (D90)

Master: `webtyp/docs/ARCHITECTURE_MASTER_PLAN.md` (D90). Blocks: F4·2 Stage 3 (`crud/docs/PLAN_VERSIONS.md`).

## Why

- `definitionc` writes two different things into every `definition_gen.go`: the **model** (struct, `Schema`,
  `Pointers`, codec, `<T>List`, `<T>_` column names — needs only `webtyp.com/model`) and two **query helpers bound to
  one engine**, `ReadOne<T>(qb *orm.QB, model *T)` and `ReadAll<T>(qb *orm.QB)`. So every package that declares a
  table imports `webtyp.com/orm`, the implementation of `crud.Store` (api-harness rule 9: a contract never imports its
  implementation). The day the contract itself needs a table — `crud`'s `record_version` (F4·2) — it is an import cycle:
  `crud` → `orm` → `crud`.
- The helpers add nothing: `ReadOne<T>` calls `qb.ReadOne()` and returns its **second** argument, which is not the
  record `qb.ReadOne()` filled when the caller passes a different one (the documented example in `orm/README.md` and
  `veltylabs/modules/README.md` does exactly that and returns an empty record; `payment_manager/repository.go:16`
  carries a comment warning about it). `ReadAll<T>` is `qb.ReadAll` + `append`. 276 copies across 39 generated files.
- Fix at the root: `orm` reads straight into the generated list (`model.FielderSlice`, which every `<T>List` already
  implements), callers use `qb.ReadOne()` / `qb.ReadList(&list)`, and `definitionc` stops writing the helpers and the
  `orm` import. No special case for `crud`.

## Design gate

1. **Prior art:** `database/sql` `Rows.Scan` into caller-owned destinations; in this ecosystem `model.FielderSlice`
   (`Append() Fielder`) already exists so code fills lists without reflection (`json` decodes into it the same way).
2. **Novice-name test:** `qb.ReadList(&patients)` — «read the list into patients».
3. **Complexity ledger:** `orm` +1 method; `definitionc` −2 generated functions per table, −1 import; 143 call sites
   become one line each.
4. **Where it belongs:** reading rows is `orm`'s; the list type is the model's (generated). Neither knows the other
   beyond `model.FielderSlice`.
5. **What it deletes:** every `ReadOne<T>`/`ReadAll<T>` (276), the `webtyp.com/orm` import of every generated file,
   and the trap «pass the same model you gave to Query».

## Tools

```bash
go install webtyp.com/devflow/cmd/gotest@latest
export PATH="$PATH:$(go env GOPATH)/bin"
```

`definitionc` is installed from the local tree in Stage 3 (`go install ./cmd/definitionc` in `webtyp/definitionc`).
Only `go get`/`go mod tidy` write `go.mod`/`go.sum`; never hand-write a hash.

## APIs used

| Symbol | Signature | File |
|---|---|---|
| `orm.(*QB).ReadOne` | `func (qb *QB) ReadOne() error` — scans into the model given to `db.Query(m)`; `orm.ErrNotFound` when no row | `orm/qb.go:103` |
| `orm.(*QB).ReadAll` | `func (qb *QB) ReadAll(new func() model.Model, onRow func(model.Model)) error` | `orm/qb.go:138` |
| `model.FielderSlice` | `interface { Len() int; At(i int) Fielder; Append() Fielder }` | `model/interface.go:26` |
| `model.Fielder` | `interface { Schema() []Field; Pointers() []any }` | `model/interface.go:13` |
| generated `<T>List` | `type <T>List []*<T>`; `func (s *<T>List) Append() model.Fielder` (pointer receiver: pass `&list`) | every `definition_gen.go` |

If a signature differs from this table, stop and write it in the master's Bloqueos; never adapt by guessing.

## Stage 1 — `orm`: `ReadList` (apply exactly)

`qb.go`: the body of `ReadAll` moves into a private `readRows`; `ReadAll` and the new `ReadList` call it.

```go
// ReadAll executes the query and returns all results.
func (qb *QB) ReadAll(new func() model.Model, onRow func(model.Model)) error {
	var m model.Model
	return qb.readRows(func() []any { m = new(); return m.Pointers() }, func() { onRow(m) })
}

// ReadList executes the query and appends every row to list, a generated <T>List:
//
//	var patients PatientList
//	err := db.Query(&Patient{}).Where(Patient_.TenantId).Eq(tenant).ReadList(&patients)
//
// On an error the rows read so far stay in list.
func (qb *QB) ReadList(list model.FielderSlice) error {
	return qb.readRows(func() []any { return list.Append().Pointers() }, func() {})
}

// readRows runs the query; for each row, next gives the destinations to scan into and done is called after the scan.
func (qb *QB) readRows(next func() []any, done func()) error {
	… the current body of ReadAll, unchanged, except the loop:
	for rows.Next() {
		if err := rows.Scan(next()...); err != nil {
			return err
		}
		done()
	}
	return rows.Err()
}
```

Test in `tests/core_test.go`, inside `RunCoreTests`, right after `t.Run("ReadAll", …)`:

```go
	// 5b. ReadList appends one row per result to the generated list
	t.Run("ReadList", func(t *testing.T) {
		mockCompiler := &mock.Compiler{}
		mockExec := &mock.Executor{ReturnQueryRows: &mock.Rows{Count: 2}}
		db := orm.New(mockConn{Executor: mockExec, Compiler: mockCompiler})

		var users UserList
		if err := db.Query(&User{}).ReadList(&users); err != nil {
			t.Fatalf("ReadList failed: %v", err)
		}
		if mockCompiler.LastQuery.Action != storage.ActionReadAll {
			t.Errorf("Expected ActionReadAll, got %v", mockCompiler.LastQuery.Action)
		}
		if users.Len() != 2 {
			t.Errorf("Expected 2 users, got %d", users.Len())
		}
	})
```

(`User`/`UserList` are the generated types of `orm/tests/definition_gen.go`.) `docs/TESTS.md`: its row if the file
lists `core_test.go` subtests; otherwise nothing. `README.md` «3. Use it»:

```go
func GetUser(db *orm.DB, id string) (*user.User, error) {
    u := &user.User{}
    if err := db.Query(u).Where(user.User_.Id).Eq(id).ReadOne(); err != nil {
        return nil, err
    }
    return u, nil
}

func ActiveUsers(db *orm.DB) (user.UserList, error) {
    var list user.UserList
    err := db.Query(&user.User{}).Where(user.User_.IsActive).Eq(true).ReadList(&list)
    return list, err
}
```

and in «The generator produces» the line `ReadOneT()`, `ReadAllT()`, `TList` type becomes «`TList` (read into it with
`qb.ReadList(&list)`) and `T_` column names (for DB models)».

`gotest` in `orm/` ✅.

## Stage 2 — every caller (mechanical; helpers still exist, so each repo compiles on its own)

In each repo below: add `replace webtyp.com/orm => <relative path to webtyp/orm>` to `go.mod` (and to `tests/go.mod`
when the repo's tests call a helper), `go mod tidy`, rewrite with the rules, `gotest` ✅. Then list the repo and its new
`replace` in the master's «Trabajo local» of the F4 wave.

**Rules.** `qb` stands for any `*orm.QB` expression, inline or a variable. The record `ReadOne` fills is **the one given
to `Query(…)`**. If the second argument of a `ReadOne<T>` call is not that same variable, today's code returns an
empty record: use the `Query` one and write the file:line in the master's Bloqueos («ReadOne returned the wrong record»).

| Today | Becomes |
|---|---|
| `_, err := ReadOneX(qb, &v)` / `_, err = …` | `err := qb.ReadOne()` / `err = qb.ReadOne()` |
| `if _, err := ReadOneX(qb, &v); cond {` | `if err := qb.ReadOne(); cond {` |
| `v, err := ReadOneX(qb, v)` (same variable) | `err := qb.ReadOne()` (`err = …` if `err` is already declared in the scope) |
| `w, err := ReadOneX(qb, v)` (other name) | `err := qb.ReadOne()`, then `w := v` right after the `if err != nil {…}` block (if `w` is read before it, use `v` there) |
| `return ReadOneX(qb, v)` | `if err := qb.ReadOne(); err != nil {` `return nil, err` `}` `return v, nil` |
| `pkg.ReadOneX(qb, &v)` (result ignored, tests) | `qb.ReadOne()` (keep any `_ =` / `_, _ =` as `_ =`) |
| `list, err := ReadAllX(qb)` | `var list XList` + `err := qb.ReadList(&list)` |
| `list, err = ReadAllX(qb)` (`list` declared before) | `var got XList` + `err = qb.ReadList(&got)` + `list = got` |
| `list, _ := ReadAllX(qb)` | `var list XList` + `_ = qb.ReadList(&list)` |
| `return ReadAllX(qb)` | `var list XList` + `err := qb.ReadList(&list)` + `return list, err` |

`XList` keeps the package qualifier of the call (`outbox.ReadAllMutation(qb)` → `var list outbox.MutationList`).
Worked examples from the tree:

```go
// webtyp/rbac/rbac.go:79 — return ReadOneRole(qb, r)
if err := qb.ReadOne(); err != nil {
	return nil, err
}
return r, nil

// webtyp/idempotency/store.go — left, err := idempotency.ReadAllRecord(e.db.Query(&idempotency.Record{}))
var left idempotency.RecordList
err := e.db.Query(&idempotency.Record{}).ReadList(&left)

// veltylabs/modules/alert_manager/module.go:435 — r, err := ReadOneAlertRecord(rqb, &rec)
err := rqb.ReadOne()
… (the existing if err != nil block)
r := &rec
```

**Inventory** (143 calls; the grep below must list exactly these files before, and nothing after):

| Repo | Files (calls) |
|---|---|
| `webtyp/rbac` | `rbac.go` (16), `subject_grants.go` (4), `migrate.go` (1), `tests/rbac_test.go` (1, a comment: reword without the helper name) |
| `webtyp/access` | `audit.go` (1), `record_links.go` (2) |
| `webtyp/auth` | `authority/identities.go` (8), `authority/users.go` (6), `authority/sessions.go` (3), `authority/ports.go` (2), `authority/module.go` (1), `passkey/passkey.go` (5), `tests/internet_door_test.go`, `tests/sliding_session_test.go`, `tests/suspend_test.go` (1 each) |
| `webtyp/outbox` | `outbox.go` (9), `tests/outbox_test.go` (8) |
| `webtyp/idempotency` | `store.go` (1), `tests/idempotency_test.go` (1) |
| `webtyp/externalcalls` | `externalcalls.go` (2), `tests/queue_test.go` (1) |
| `webtyp/dbsync` | `sync.go` (4), `tests/typed_ops_test.go` (1) |
| `webtyp/appkit` | `backend/external_calls.go` (1), `tests/external_calls_test.go` (2) |
| `webtyp/goflare-demo` | `modules/contact/list_handler.go` (1), `modules/contact/handler_test.go` (1) |
| `veltylabs/iam` | `config/projects.go` (4), `config/routes.go` (1), `config/admin_handlers.go` (1) |
| `veltylabs/site_manager` | `access.go` (2), `member.go` (1), `publish.go` (1), `tests/conformance_test.go` (1) |
| `veltylabs/modules/alert_manager` | `module.go` (14), `tests/record_test.go` (1), `tests/reload_test.go` (1) |
| `veltylabs/modules/clinical_encounter` | `supply.go` (5), `patients.go` (1) |
| `veltylabs/modules/device_manager` | `module.go` (3), `interface.go` (2), `zone.go` (2), `network.go` (1) |
| `veltylabs/modules/network_manager` | `module.go` (2) |
| `veltylabs/modules/payment_manager` | `repository.go` (3; also delete the comment «p debe ser el mismo modelo…», now meaningless), `receipt.go` (1) |
| `veltylabs/modules/service_catalog` | `module.go` (8), `recipe.go` (1) |
| `veltylabs/modules/work_schedule` | `module.go` (2) |

```bash
# from ~/Dev/Project: the generated helper names, then their callers outside generated files
grep -rhoE --include=*_gen.go "^func (ReadOne|ReadAll)[A-Za-z0-9]+" webtyp veltylabs | awk '{print $2}' | sort -u > /tmp/helpers.txt
grep -rnE --include=*.go "\b($(paste -sd'|' /tmp/helpers.txt))\(" webtyp veltylabs | grep -v "_gen.go:\|_orm.go:\|/testdata/\|/definitionc/"
```

Not touched: `veltylabs/site_content/*_orm.go` (legacy files of the old `ormc`, no `definition.go`, nobody calls them).

## Stage 3 — `definitionc`: the model only (apply exactly)

`generate.go`, `GenerateForFile`:
- delete `hasORM := false` and, at the top of the first `for _, info := range infos {` loop, the whole
  `if !info.NoDB { hasORM = true } else { … }` block (it only sets `hasORM`); the rest of that loop (the kind imports)
  stays;
- delete `if hasORM { buf.Write("\t\"webtyp.com/orm\"\n") }`;
- delete the `// Typed Read Operations` block (`ReadOne%s` and `ReadAll%s`, from the comment to the second
  `buf.Write("}\n\n")`). The `%s_` descriptor before it and `// SchemaExt` after it stay.

`parse_generated.go` (read-only modules): a struct is a table when the file has `ReadOne<T>`/`ReadAll<T>` (files
generated before this plan) **or** a package var named `<T>_` (every file from now on; `NoDB` structs get none). In the
first loop over `node.Decls`, add:

```go
		if gen, ok := decl.(*ast.GenDecl); ok && gen.Tok == token.VAR {
			for _, spec := range gen.Specs {
				if vs, ok := spec.(*ast.ValueSpec); ok && len(vs.Names) == 1 && strings.HasSuffix(vs.Names[0].Name, "_") {
					dbStructs[strings.TrimSuffix(vs.Names[0].Name, "_")] = true // <T>_: the column names of a table
				}
			}
			continue
		}
```

(placed before `fn, ok := decl.(*ast.FuncDecl)`), and update the comments above `dbStructs` and above
`if !allAreDB && !dbStructs[structName]` to name both markers.

Tests:
- `tests/definitionc_test.go:40-41`: remove the two `ReadOneUser`/`ReadAllUser` expected strings and add, after the
  loop:
  ```go
  		for _, gone := range []string{"webtyp.com/orm", "func ReadOneUser(", "func ReadAllUser("} {
  			if strings.Contains(content, gone) {
  				t.Errorf("the generated model must not reach orm: found %q", gone)
  			}
  		}
  ```
- `parse_generated_test.go`: new `TestParseGenerated_DescriptorMarksTable`, a copy of `TestParseGenerated_NoDB` whose
  content drops `import "webtyp.com/orm"` and the `ReadOneUser` line and adds `var User_ = struct{ Id string }{Id: "id"}`;
  same two assertions (`users` present, `form_args` absent).
- `tests/module_gen_test.go`: **no** `TestModule_NoORMHelpersInAPackageORMImports`, and no `orm_imports.go` (the
  former Stage 2b of F4·2 is cancelled; if the executor already wrote them, delete them).
- `docs/TESTS.md`: the new row(s), and the 7 rows it still lacks for `rules_parse_test.go` and `wire_list_test.go`
  (the tests index check lists them).

`docs/ARCHITECTURE.md`: line 22 (`webtyp/orm` … «imported by generated read helpers») becomes «not imported by
generated code: callers read with `qb.ReadOne()` / `qb.ReadList(&list)`»; line 160 (`webtyp/orm` — «when the model has
DB role (query helpers `*orm.QB`)») is deleted. `README.md`: if it lists what is generated, drop `ReadOne/ReadAll`.

`gotest` in `definitionc/` ✅ (tests index included); `go install ./cmd/definitionc`.

## Stage 4 — regenerate

Run `definitionc` (it tidies the module) in each directory below; then `grep -c "webtyp.com/orm" definition_gen.go`
→ 0, and `gotest` in the repo ✅. A repo whose code still imports `orm` keeps it in `go.mod` (tidy decides).

```
webtyp: access agentmemory auth/authority auth/clientassertion auth/devicepermit auth/passkey changelog crud dbsync
        externalcalls goflare-demo/modules/contact idempotency orm/tests outbox palette preferences/mine rbac
        definitionc/tests definitionc/tests/testdata/fixturecrud
veltylabs: iam/config site_manager modules/{agreement_manager,alert_manager,appointment_booking,business_calendar,
        cash_manager,chat_room,client_directory,clinical_encounter,device_manager,editorial,network_manager,
        payment_manager,pharmacy_manager,room_layout,service_catalog,staff_manager,supply_manager,work_schedule}
```

`crud`: this regenerates the `definition_gen.go` of F4·2 Stage 3 without `orm` — the import cycle is gone. A repo
whose `gotest` already failed before this plan for another wave (`appointment_booking/seed/demo.go:317`) only needs
`go build ./...` ✅ here.

## Stage 5 — documentation

- `veltylabs/modules/README.md:116` and `:191`: drop `ReadOneX`/`ReadAllX` from the list of generated code;
  «ORM query patterns» (`:233-250`) becomes the two calls of Stage 1's README example with `CatalogItem`.
- `veltylabs/modules/work_schedule/AGENTS.md:64,67`: «issues `ReadOneX`/`ReadAllX` queries» → «reads with
  `qb.ReadOne()` / `qb.ReadList(&list)`».
- `webtyp/view/docs/LIST_PAGING.md:55`: `rows, err := ReadAllThing(qb)` → `var rows ThingList` +
  `err := qb.ReadList(&rows)`.
- Skill `form-codegen` (`webtyp/devskills/skills/form-codegen/SKILL.md`): if it lists what definitionc generates,
  the list has no `ReadOne/ReadAll`; then run the devskills sync (skill `devskills`).

## Stages

| # | Repo | Result |
|---|---|---|
| 1 | `orm` | `qb.ReadList`, test, README |
| 2 | 18 caller repos | no call to a generated helper; `replace` to local `orm` |
| 3 | `definitionc` | generates the model only; `T_` marks a table |
| 4 | 39 generated dirs | regenerated without `orm` |
| 5 | docs + skill | no mention of the helpers |

## Delivery check

```bash
gotest                                   # orm/, definitionc/, and every repo of Stages 2 and 4 ✅
# from ~/Dev/Project:
grep -rln --include=*_gen.go '"webtyp.com/orm"' webtyp veltylabs                  # → empty
grep -rnE --include=*_gen.go "^func (ReadOne|ReadAll)[A-Z]" webtyp veltylabs      # → empty
grep -rnE --include=*.go "\b(ReadOne|ReadAll)[A-Z][A-Za-z0-9]*\(" webtyp veltylabs | grep -v "_orm.go:\|/site_content/"  # → empty
grep -rn --include=*.go "ormImports\|NoORMHelpers" webtyp/definitionc              # → empty
grep -rnE "ReadOne[A-Z<]|ReadAll[A-Z<]|ReadOneX|ReadAllX" --include=*.md webtyp veltylabs | grep -v "PLAN_\|MASTER_PLAN\|LAST_PLAN\|PERFORMANCE.md"  # → empty
```
