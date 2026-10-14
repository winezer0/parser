package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCppNestedVisibilityEvidence keeps internal linkage and friendship within their lexical owners.
func TestCppNestedVisibilityEvidence(t *testing.T) {
	const source = `namespace { namespace detail { void hidden() {} } }
namespace public_ns { void visible() {} }
static void localOnly() {}
struct Record { int field; };
class Outer {
  friend class OwnFriend;
  class Inner { friend class InnerFriend; };
protected:
  int protectedValue;
private:
  int privateValue;
public:
  int publicValue;
};`
	result, err := NewCppExtractor().Extract("visibility.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"hidden": basetypes.VisibilityPrivate, "visible": basetypes.VisibilityPublic, "localOnly": basetypes.VisibilityPrivate, "field": basetypes.VisibilityPublic,
		"protectedValue": basetypes.VisibilityProtected, "privateValue": basetypes.VisibilityPrivate, "publicValue": basetypes.VisibilityPublic}
	for _, node := range result.Nodes {
		if visibility, ok := want[node.Name]; ok {
			if node.Meta[basetypes.MetaVisibility] != visibility {
				t.Errorf("%s visibility=%v want %s", node.Name, node.Meta[basetypes.MetaVisibility], visibility)
			}
			delete(want, node.Name)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing declarations=%v", want)
	}
	node, src := cppContractSyntax(t, source, "class_specifier")
	friends := cppFriendOwners(node, src)
	if len(friends) != 1 || friends[0] != "OwnFriend" {
		t.Errorf("outer friends=%v", friends)
	}
}
