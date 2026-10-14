package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPHPLaravelInstanceBindingKeepsConstructedImplementation checks concrete instance evidence.
func TestPHPLaravelInstanceBindingKeepsConstructedImplementation(t *testing.T) {
	const source = `<?php
class Contract {}
class Impl {}
class Provider {
    function register() { $this->app->instance(Contract::class, new Impl()); }
}
`
	result, err := NewPHPExtractor().Extract("instance.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	token, implementation := false, false
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeProvides || edge.Line != 5 {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name == "Contract" && edge.Meta[basetypes.MetaBinding] == "instance" {
			token = true
		}
		if target.Name == "Impl" && edge.Meta[basetypes.MetaProvidesFor] == "Contract" {
			implementation = true
		}
	}
	if !token || !implementation {
		t.Errorf("instance binding: token=%v implementation=%v", token, implementation)
	}
}
