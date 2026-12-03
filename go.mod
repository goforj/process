module github.com/goforj/process

go 1.27.0

require (
	golang.org/x/sys v0.50.0
	golang.org/x/term v0.48.0
	gopkg.in/yaml.v3 v3.0.1
)

retract (
	v1.0.1 // Retraction-only correction.
	v1.0.0 // Published unintentionally during the module migration.
)
