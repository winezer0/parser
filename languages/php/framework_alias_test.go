package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPHPFrameworkAttributeAliases checks imported framework attribute identities.
func TestPHPFrameworkAttributeAliases(t *testing.T) {
	const source = `<?php
use Symfony\Component\EventDispatcher\Attribute\AsEventListener as Listen;
use Symfony\Component\Messenger\Attribute\AsMessageHandler as Handle;
use Doctrine\ORM\Mapping\Entity as Model;
class User {
    #[Listen(event: App\Event\Created::class)]
    public function onCreated() {}
    #[Handle(handles: App\Message\Created::class)]
    public function onMessage() {}
}
#[Model]
class Order {}
`
	result, err := NewPHPExtractor().Extract("aliases.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var events, messages, tables int
	for _, edge := range result.Edges {
		if edge == nil {
			continue
		}
		if edge.Kind == basetypes.EdgeConsumes && edge.Meta[basetypes.MetaSymfonyEvent] == "App\\Event\\Created" {
			events++
		}
		if edge.Kind == basetypes.EdgeConsumes && edge.Meta[basetypes.MetaSymfonyMessage] == "App\\Message\\Created" {
			messages++
		}
		if edge.Kind == basetypes.EdgeModelsTable && edge.Meta[basetypes.MetaTableName] == "orders" {
			tables++
		}
	}
	if events != 1 || messages != 1 || tables != 1 {
		t.Fatalf("event=%d message=%d table=%d", events, messages, tables)
	}
}

// TestPHPUnrelatedFrameworkAliasesRejectSemanticEdges checks import identity.
func TestPHPUnrelatedFrameworkAliasesRejectSemanticEdges(t *testing.T) {
	const source = `<?php
use Other\Attribute\AsEventListener;
use Other\Attribute\AsMessageHandler;
use Other\Mapping\Entity;
class User {
    #[AsEventListener(event: App\Event\Created::class)]
    public function onCreated() {}
    #[AsMessageHandler(handles: App\Message\Created::class)]
    public function onMessage() {}
}
#[Entity]
class Order {}
`
	result, err := NewPHPExtractor().Extract("other.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge != nil && (edge.Kind == basetypes.EdgeConsumes || edge.Kind == basetypes.EdgeModelsTable) {
			t.Fatalf("unrelated attribute produced framework edge: %#v", edge)
		}
	}
}
