package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestFullyQualifiedUseImportIsCanonicalized(t *testing.T) {
	result, err := NewPHPExtractor().Run("app.php", []byte(`<?php
use \App\Service\Foo;
`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, fact := range result.ImportBindingFacts {
		if fact.ImportedName == "Foo" {
			if fact.ImportPath != `App\Service\Foo` || fact.LocalName != "Foo" || fact.BindingKind != basetypes.ImportBindingKindParser {
				t.Fatalf("fully qualified PHP binding = %#v", fact)
			}
			return
		}
	}
	t.Fatal("expected fully qualified PHP import binding")
}
