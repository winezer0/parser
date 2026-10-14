package cpp

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCppQualifiedFriendKeepsFullTypeName checks access-scope evidence.
func TestCppQualifiedFriendKeepsFullTypeName(t *testing.T) {
	src := []byte(`namespace ns { class Trusted; }
class Vault { friend class ns::Trusted; friend class Other; friend class ns::Trusted; };
`)
	result, err := NewCppExtractor().Extract("friend.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindType && node.Name == "Vault" {
			friends, _ := node.Meta[basetypes.MetaFriendOwners].([]string)
			if !reflect.DeepEqual(friends, []string{"ns::Trusted", "Other"}) {
				t.Fatalf("friend owners=%v", friends)
			}
			return
		}
	}
	t.Fatal("missing Vault")
}
