// Separate test module: isolates codegen fixture deps (orm runtime for
// generated models) so the root webtyp.com/definitionc module stays
// fmt + model + modfind only.
module webtyp.com/definitionc/tests

go 1.26.8

require (
	webtyp.com/definitionc v0.1.54
	webtyp.com/json v0.5.40
	webtyp.com/model v0.2.32
	webtyp.com/orm v0.12.45
	webtyp.com/time v0.6.8
)

require (
	webtyp.com/calendar v0.1.0 // indirect
	webtyp.com/crud v0.0.34 // indirect
	webtyp.com/definitioncheck v0.0.10 // indirect
	webtyp.com/escape v0.1.0 // indirect
	webtyp.com/events v0.1.17 // indirect
	webtyp.com/files v0.0.4 // indirect
	webtyp.com/filetype v0.1.4 // indirect
	webtyp.com/fmt v1.0.4 // indirect
	webtyp.com/modfind v0.0.11 // indirect
	webtyp.com/msgtype v0.1.2 // indirect
	webtyp.com/router v0.5.20 // indirect
	webtyp.com/securityevent v0.0.2 // indirect
	webtyp.com/storage v0.2.9 // indirect
)

replace webtyp.com/definitionc => ..
