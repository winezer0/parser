package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPHPDoctrineTableIgnoresUnrelatedNameText checks table-name argument identity.
func TestPHPDoctrineTableIgnoresUnrelatedNameText(t *testing.T) {
	const source = `<?php
#[Entity]
#[Table(label: 'name: forged')]
class User {}
`
	result, err := NewPHPExtractor().Extract("table_collision.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var conventional, forged bool
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindTable {
			continue
		}
		if node.Name == "users" {
			conventional = true
		}
		if node.Name == "forged" {
			forged = true
		}
	}
	if !conventional || forged {
		t.Errorf("table identity: conventional=%v forged=%v", conventional, forged)
	}
}
