package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPHPFrameworkTargetAndTableAliases checks imported class targets and table names.
func TestPHPFrameworkTargetAndTableAliases(t *testing.T) {
	const source = `<?php
use App\Event\Created as EventAlias;
use App\Message\Created as MessageAlias;
use App\Observer\UserObserver as ObserverAlias;
use Doctrine\ORM\Mapping\Entity as Model;
use Doctrine\ORM\Mapping\Table as TableAlias;
class Handler {
    #[AsEventListener(event: EventAlias::class)]
    public function onEvent() {}
    #[AsMessageHandler(handles: MessageAlias::class)]
    public function onMessage() {}
}

#[Model]
#[TableAlias(name: 'actual_users')]
#[ObservedBy(ObserverAlias::class)]
class User {}
`
	result, err := NewPHPExtractor().Extract("targets.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var event, message, observer, table int
	for _, edge := range result.Edges {
		if edge == nil {
			continue
		}
		switch {
		case edge.Meta[basetypes.MetaSymfonyEvent] == `App\Event\Created`:
			event++
		case edge.Meta[basetypes.MetaSymfonyMessage] == `App\Message\Created`:
			message++
		case edge.Meta[basetypes.MetaLaravelObserver] == `App\Observer\UserObserver`:
			observer++
		case edge.Kind == basetypes.EdgeModelsTable && edge.Meta[basetypes.MetaTableName] == "actual_users":
			table++
		}
	}
	if event != 1 || message != 1 || observer != 1 || table != 1 {
		t.Fatalf("event=%d message=%d observer=%d table=%d", event, message, observer, table)
	}
}

// TestPHPFrameworkStringTargetDoesNotExpandImport checks literal argument identity.
func TestPHPFrameworkStringTargetDoesNotExpandImport(t *testing.T) {
	const source = `<?php
use App\Event\Created as EventAlias;
class Handler {
    #[AsEventListener(event: 'EventAlias')]
    public function onEvent() {}
}
`
	result, err := NewPHPExtractor().Extract("literal.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var literals int
	for _, edge := range result.Edges {
		if edge == nil {
			continue
		}
		if edge.Meta[basetypes.MetaSymfonyEvent] == `App\Event\Created` {
			t.Fatal("string literal was rewritten through import")
		}
		if edge.Meta[basetypes.MetaSymfonyEvent] == "EventAlias" {
			literals++
		}
	}
	if literals != 1 {
		t.Fatalf("literal event edges=%d", literals)
	}
}
