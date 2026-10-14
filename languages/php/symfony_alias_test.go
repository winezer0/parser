package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestSymfonyRouteImportAlias verifies that imported route aliases are consumed.
func TestSymfonyRouteImportAlias(t *testing.T) {
	const source = `<?php
use Symfony\Component\Routing\Annotation\Route as WebRoute;
class Controller {
    #[WebRoute('/aliased')]
    public function index() {}
}
`
	result, err := NewPHPExtractor().Extract("route.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaContractID] == "http::ANY::/aliased" {
			return
		}
	}
	t.Fatal("imported Symfony Route alias did not produce a route")
}

// TestUnrelatedRouteAliasDoesNotCreateSymfonyRoute rejects an unrelated import.
func TestUnrelatedRouteAliasDoesNotCreateSymfonyRoute(t *testing.T) {
	for _, source := range []string{`<?php
use Other\Routing\Route as WebRoute;
class Controller {
    #[WebRoute('/unrelated')]
    public function index() {}
}
	`, `<?php
use Other\Routing\Route;
class Controller {
    #[Route('/unrelated')]
    public function index() {}
}
	`} {
		result, err := NewPHPExtractor().Extract("route.php", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, node := range result.Nodes {
			if node != nil && node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkSymfony {
				t.Fatalf("unrelated attribute created Symfony route: %#v", node.Meta)
			}
		}
	}
}
