package metaconfig

import (
	"errors"
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"
)

// TestStrictContentLoading rejects unknown model fields and additional documents before publication.
func TestStrictContentLoading(t *testing.T) {
	for _, test := range []struct{ name, yaml, failure string }{
		{"valid", "name: Read\nkind: method\n", ""},
		{"unknown model field", "content_model: {id: model, version: 1, effects: [], typo: true}", "field typo not found"},
		{"invalid first document", "name: [", "catalog.yaml"},
		{"additional document", "name: Read\n---\nname: Other", "multiple YAML documents"},
		{"invalid trailing document", "name: Read\n---\n[", "invalid trailing YAML"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var symbol SymbolSpec
			err := LoadFile(fstest.MapFS{"catalog.yaml": {Data: []byte(test.yaml)}}, "catalog.yaml", &symbol)
			if test.failure == "" {
				require.NoError(t, err)
				require.Equal(t, "Read", symbol.Name)
				return
			}
			require.ErrorContains(t, err, test.failure)
		})
	}
	var symbol SymbolSpec
	require.ErrorContains(t, LoadFile(fstest.MapFS{}, "missing.yaml", &symbol), "read missing.yaml")
	require.NoError(t, ValidateSchema(CurrentSchemaVersion))
	require.Error(t, ValidateSchema(CurrentSchemaVersion+1))
}

// TestCatalogBatchLoadOrderAndFailures preserves deterministic model loading and wrapped causes.
func TestCatalogBatchLoadOrderAndFailures(t *testing.T) {
	files := fstest.MapFS{"b.yaml": {Data: []byte("b")}, "a.yaml": {Data: []byte("a")}}
	var order []string
	require.NoError(t, LoadFS(files, "*.yaml", func(name string, data []byte) error {
		order = append(order, name+":"+string(data))
		return nil
	}))
	require.Equal(t, []string{"a.yaml:a", "b.yaml:b"}, order)
	failure := errors.New("invalid model")
	require.ErrorIs(t, LoadFS(files, "*.yaml", func(string, []byte) error { return failure }), failure)
	require.Error(t, LoadFS(files, "[", func(string, []byte) error { return nil }))
	require.ErrorContains(t, LoadFS(fstest.MapFS{"directory": {Mode: fs.ModeDir}}, "*", func(string, []byte) error { return nil }), "read directory")
}

// TestContentCatalogIdentities validates the real reader type and response field namespace.
func TestContentCatalogIdentities(t *testing.T) {
	types, err := (SymbolCatalog{Types: []TypeSpec{{Package: " io ", Name: " Reader "}}}).NamedTypes("catalog")
	require.NoError(t, err)
	require.Equal(t, []TypeSpec{{Package: "io", Name: "Reader"}}, types)
	_, err = (SymbolCatalog{Types: append(types, types[0])}).NamedTypes("catalog")
	require.EqualError(t, err, "catalog type io.Reader is duplicated")
	_, err = (SymbolCatalog{Types: []TypeSpec{{Name: "Reader"}}}).NamedTypes("catalog")
	require.Error(t, err)
	field := FieldSpec{Package: " net/http ", Receiver: " Response ", Name: " Body ", Type: " io.ReadCloser "}
	fields, err := (SymbolCatalog{Fields: []FieldSpec{field}}).TypedFields("catalog")
	require.NoError(t, err)
	require.Equal(t, []FieldSpec{{Package: "net/http", Receiver: "Response", Name: "Body", Type: "io.ReadCloser"}}, fields)
	_, err = (SymbolCatalog{Fields: append(fields, fields[0])}).TypedFields("catalog")
	require.EqualError(t, err, "catalog field Response.Body is duplicated")
	field.Type = ""
	_, err = (SymbolCatalog{Fields: []FieldSpec{field}}).TypedFields("catalog")
	require.Error(t, err)
}
