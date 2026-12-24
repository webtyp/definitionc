// Separate test module: isolates codegen fixture deps (orm runtime for
// generated models) so the root webtyp.com/definitionc module stays
// fmt + model + modfind only.
module webtyp.com/definitionc/tests

go 1.26.8

require (
	webtyp.com/definitionc v0.1.65
	webtyp.com/json v0.5.40
	webtyp.com/model v0.2.39
	webtyp.com/time v0.6.10
)

require (
	webtyp.com/calendar v0.1.1 // indirect
	webtyp.com/context v0.0.23 // indirect
	webtyp.com/definitioncheck v0.0.21 // indirect
	webtyp.com/escape v0.1.0 // indirect
	webtyp.com/fmt v1.0.4 // indirect
	webtyp.com/js v0.1.15 // indirect
	webtyp.com/modfind v0.0.12 // indirect
	webtyp.com/msgtype v0.1.2 // indirect
)

replace webtyp.com/definitionc => ..
