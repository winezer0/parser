package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPHPMultiplePropertyDeclaratorsKeepTypes checks each field in one declaration has its own type edge.
func TestPHPMultiplePropertyDeclaratorsKeepTypes(t *testing.T) {
	const source = `<?php
class Service {}
class Holder {
    private Service $primary, $backup;
    function run() { $this->primary->execute(); $this->backup->execute(); }
}
`
	result, err := NewPHPExtractor().Extract("multiple_properties.php", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"primary": false, "backup": false}
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindField {
			continue
		}
		if _, ok := want[node.Name]; ok {
			if node.Meta[basetypes.MetaFieldType] != "service" {
				t.Errorf("%s type=%#v", node.Name, node.Meta)
			}
			want[node.Name] = true
		}
	}
	for name, found := range want {
		if !found {
			t.Errorf("missing field %s", name)
		}
	}
	count := 0
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls || edge.Line != 5 {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Method == "execute" || target.Name == "execute" {
			if target.TypeName != "service" {
				t.Errorf("receiver=%#v", target)
			}
			count++
		}
	}
	if count != 2 {
		t.Errorf("calls=%d", count)
	}
}
