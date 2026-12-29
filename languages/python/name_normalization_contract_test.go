package python

import "testing"

// TestPythonNameNormalizationContracts checks type and ORM naming boundaries.
func TestPythonNameNormalizationContracts(t *testing.T) {
	types := []struct{ raw, want string }{{"pkg.User[int]", "User"}, {"*pkg.User", "User"}, {"typing.List[str]", "List"}, {"  int  ", "int"}, {"str", "str"}, {"list[str]", "list"}, {"vendor.str", "vendor.str"}, {"Any", ""}, {"None", ""}, {"", ""}}
	for _, tc := range types {
		if got := normalizePyTypeName(tc.raw); got != tc.want {
			t.Errorf("type %q=%q, want %q", tc.raw, got, tc.want)
		}
	}
	tables := []struct{ class, want string }{{"Category", "categories"}, {"Toy", "toys"}, {"Status", "statuses"}, {"Box", "boxes"}, {"Church", "churches"}, {"Dish", "dishes"}, {"", ""}}
	for _, tc := range tables {
		if got := pyDefaultTableName(tc.class); got != tc.want {
			t.Errorf("table %q=%q, want %q", tc.class, got, tc.want)
		}
	}
}

// TestPythonImportModuleClassification checks standard and third-party module classes.
func TestPythonImportModuleClassification(t *testing.T) {
	cases := []struct {
		path     string
		external bool
	}{{"os.path", false}, {"asyncio.tasks", false}, {"fastapi.routing", true}, {"django.db", true}}
	for _, tc := range cases {
		if got := isExternalPyImport(tc.path); got != tc.external {
			t.Errorf("module %q external=%v", tc.path, got)
		}
	}
}
