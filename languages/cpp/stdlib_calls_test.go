package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestCppAnnotatesCstdlibCalls(t *testing.T) {
	source := []byte(`#include <cstdlib>
#include <string>

void run(std::string cmd) {
    system(cmd.c_str());
}
`)
	result, err := NewCppExtractor().Extract("main.cpp", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name != "system" {
			continue
		}
		if target.PkgName != "cstdlib" || target.Language != basetypes.LanguageCpp || target.IsResolved {
			t.Fatalf("unexpected C++ standard-library target: %#v", target)
		}
		if edge.TargetModuleClass != basetypes.ModuleStandardLibrary || edge.Origin != basetypes.OriginASTInferred {
			t.Fatalf("unexpected C++ standard-library provenance: source=%q origin=%q", edge.TargetModuleClass, edge.Origin)
		}
		return
	}
	t.Fatal("expected system call edge")
}

func TestCppDoesNotAnnotateLocalSystemAsStandardLibrary(t *testing.T) {
	source := []byte(`#include <cstdlib>
#include <string>

void system(std::string cmd) {
    (void)cmd;
}

void run(std::string cmd) {
    system(cmd);
}
`)
	result, err := NewCppExtractor().Extract("main.cpp", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name == "system" && target.PkgName == "cstdlib" {
			t.Fatal("local system must not be annotated as cstdlib")
		}
	}
}

func TestCppExtractsOutOfLineMethodAndStandardCall(t *testing.T) {
	source := []byte(`#include "VulnParent.h"
#include <cstdlib>

namespace common {
    void VulnParent::exec(std::string cmd) {
        system(cmd.c_str());
    }
}
`)
	result, err := NewCppExtractor().Extract("common/VulnParent.cpp", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	var method bool
	var call bool
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindMethod && node.Name == "exec" && node.TypeName == "common::VulnParent" {
			method = true
		}
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name == "system" && target.PkgName == "cstdlib" {
			call = true
		}
	}
	if !method || !call {
		t.Fatalf("out-of-line method/call facts missing: method=%v call=%v nodes=%#v edges=%#v", method, call, result.Nodes, result.Edges)
	}
}

func TestCppExtractsOutOfLineMethodWithWindowsRelativePath(t *testing.T) {
	source := []byte(`#include "VulnParent.h"
#include <cstdlib>

namespace common {
    void VulnParent::exec(std::string cmd) {
        system(cmd.c_str());
    }
}
`)
	result, err := NewCppExtractor().Extract(`common\\VulnParent.cpp`, source, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name == "system" && target.PkgName == "cstdlib" {
			return
		}
	}
	t.Fatal("expected system call edge for Windows relative path")
}
