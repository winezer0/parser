module github.com/winezer0/parser

go 1.26.4

require (
	github.com/elixir-lang/tree-sitter-elixir v0.3.6-0.20260702090814-c4f9f5a15dda
	github.com/fwcd/tree-sitter-kotlin v0.0.0-20260411204054-55622a49bd59
	github.com/gortexhq/tree-sitter-dart v0.1.0
	github.com/gortexhq/tree-sitter-dockerfile v0.1.0
	github.com/gortexhq/tree-sitter-markdown v0.1.0
	github.com/gortexhq/tree-sitter-org-mode v0.1.0
	github.com/gortexhq/tree-sitter-protobuf v0.1.0
	github.com/gortexhq/tree-sitter-sql v0.1.0
	github.com/gortexhq/tree-sitter-swift v0.1.1-0.20260424235305-8dde3a3327dd
	github.com/stretchr/testify v1.11.1
	github.com/tree-sitter-grammars/tree-sitter-hcl v1.2.0
	github.com/tree-sitter-grammars/tree-sitter-lua v0.5.0
	github.com/tree-sitter-grammars/tree-sitter-toml v0.7.0
	github.com/tree-sitter-grammars/tree-sitter-yaml v0.7.2
	github.com/tree-sitter/go-tree-sitter v0.25.0
	github.com/tree-sitter/tree-sitter-bash v0.25.1
	github.com/tree-sitter/tree-sitter-c v0.24.2
	github.com/tree-sitter/tree-sitter-c-sharp v0.23.5
	github.com/tree-sitter/tree-sitter-cpp v0.23.4
	github.com/tree-sitter/tree-sitter-css v0.25.0
	github.com/tree-sitter/tree-sitter-go v0.25.0
	github.com/tree-sitter/tree-sitter-html v0.23.2
	github.com/tree-sitter/tree-sitter-java v0.23.5
	github.com/tree-sitter/tree-sitter-javascript v0.25.0
	github.com/tree-sitter/tree-sitter-ocaml v0.25.0
	github.com/tree-sitter/tree-sitter-php v0.24.2
	github.com/tree-sitter/tree-sitter-python v0.25.0
	github.com/tree-sitter/tree-sitter-ruby v0.23.1
	github.com/tree-sitter/tree-sitter-rust v0.24.2
	github.com/tree-sitter/tree-sitter-scala v0.26.0
	github.com/tree-sitter/tree-sitter-typescript v0.23.2
	github.com/winezer0/processkit v0.1.10
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/davecgh/go-spew v1.1.2-0.20180830191138-d8f796af33cc // indirect
	github.com/kr/pretty v0.3.1 // indirect
	github.com/mattn/go-pointer v0.0.1 // indirect
	github.com/pmezard/go-difflib v1.0.1-0.20181226105442-5d4384ee4fb2 // indirect
	github.com/rogpeppe/go-internal v1.14.1 // indirect
	golang.org/x/sys v0.47.0 // indirect
	gopkg.in/check.v1 v1.0.0-20201130134442-10cb98267c6c // indirect
)

// Built-in shard implementation, replaces github.com/mattn/go-pointer directly.
// The original project uses a single map with one global RWMutex;
// tree-sitter's Parser.ParseWithOptions triggers lock contention on every parse,
// allowing only one goroutine to parse at a time, limiting throughput.
// See internal/replace/go-pointer for the implementation.
replace github.com/mattn/go-pointer => ./go-pointer

replace github.com/winezer0/processkit => ../../processkit
