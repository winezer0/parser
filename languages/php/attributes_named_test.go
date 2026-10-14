package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPHPAttributeNamedArgumentsIgnoreEarlierStringContent checks AST argument identity.
func TestPHPAttributeNamedArgumentsIgnoreEarlierStringContent(t *testing.T) {
	const source = `<?php
#[AsEventListener(label: 'event: Fake', event: App\Event\Actual::class)]
class Listener {}
`
	result, err := NewPHPExtractor().Extract("attribute_named.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeConsumes {
			continue
		}
		count++
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name != `App\Event\Actual` || edge.Meta[basetypes.MetaSymfonyEvent] != `App\Event\Actual` {
			t.Errorf("event target=%#v meta=%#v, want App\\Event\\Actual", target, edge.Meta)
		}
	}
	if count != 1 {
		t.Errorf("event edges=%d, want 1", count)
	}
}

// TestPHPSymfonyRouteNamedPath verifies the path comes from the named argument.
func TestPHPSymfonyRouteNamedPath(t *testing.T) {
	const source = `<?php
class Controller {
 #[Route(name: 'items', path: '/api/items')]
 public function list() {}
}
`
	result, err := NewPHPExtractor().Extract("attribute_route.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkSymfony {
			continue
		}
		count++
		if node.Meta[basetypes.MetaPath] != "/api/items" {
			t.Errorf("route path=%#v, want /api/items", node.Meta[basetypes.MetaPath])
		}
	}
	if count != 1 {
		t.Errorf("route events=%d, want 1", count)
	}
}

// TestPHPFrameworkAttributeClassArguments checks named and positional class references.
func TestPHPFrameworkAttributeClassArguments(t *testing.T) {
	const source = `<?php
#[AsMessageHandler(label: 'handles: Fake', handles: App\Message\Actual::class)]
class MessageHandler {}
#[ObservedBy(App\Observer\UserObserver::class)]
class User {}
`
	result, err := NewPHPExtractor().Extract("attribute_framework.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[basetypes.EdgeKind]struct {
		meta string
		name string
	}{
		basetypes.EdgeConsumes:  {basetypes.MetaSymfonyMessage, `App\Message\Actual`},
		basetypes.EdgeAnnotated: {basetypes.MetaLaravelObserver, `App\Observer\UserObserver`},
	}
	seen := map[basetypes.EdgeKind]int{}
	for _, edge := range result.Edges {
		if edge == nil || edge.Meta == nil {
			continue
		}
		expected, ok := want[edge.Kind]
		if !ok || edge.Meta[expected.meta] == nil {
			continue
		}
		seen[edge.Kind]++
		target := basetypes.ToNodeFromID(edge.To)
		if edge.Meta[expected.meta] != expected.name || target.Name != expected.name {
			t.Errorf("edge=%#v target=%#v, want %s", edge, target, expected.name)
		}
	}
	for kind := range want {
		if seen[kind] != 1 {
			t.Errorf("%s edges=%d, want 1", kind, seen[kind])
		}
	}
}
