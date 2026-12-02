package callable

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// legacyCopyValidateParsedAccessScopes freezes the copy-based validator for differential checks.
func legacyCopyValidateParsedAccessScopes(node *basetypes.Node) error {
	if node == nil {
		return fmt.Errorf("%w: node is nil", ErrAccessScopeInvalid)
	}
	if node.AccessScopeState != basetypes.AccessScopeStateParsed && node.AccessScopeState != basetypes.AccessScopeStateUnknown && node.AccessScopeState != "" {
		return fmt.Errorf("%w: parsed state %q", ErrAccessScopeStateInvalid, node.AccessScopeState)
	}
	return legacyCopyValidateScopeFacts(node, false)
}

// legacyCopyValidateIndexedAccessScopes freezes the copy-based validator for differential checks.
func legacyCopyValidateIndexedAccessScopes(node *basetypes.Node) error {
	if node == nil {
		return fmt.Errorf("%w: node is nil", ErrAccessScopeInvalid)
	}
	if node.AccessScopeState != basetypes.AccessScopeStateComplete && node.AccessScopeState != basetypes.AccessScopeStateIncomplete {
		return fmt.Errorf("%w: indexed state %q", ErrAccessScopeStateInvalid, node.AccessScopeState)
	}
	if err := legacyCopyValidateScopeFacts(node, true); err != nil {
		return err
	}
	if node.AccessScopeState == basetypes.AccessScopeStateComplete {
		for _, boundary := range AccessScopes(node) {
			if boundary.Scope != basetypes.AccessScopeUnrestricted && (boundary.Identity == "" || (boundary.Scope == basetypes.AccessScopeDirectorySubtree && boundary.Root == "")) {
				return fmt.Errorf("%w: %s", ErrAccessScopeIdentityIncomplete, scopeKey(boundary))
			}
		}
	} else if len(AccessScopes(node)) == 0 {
		return fmt.Errorf("%w: no fact", ErrAccessScopeIdentityIncomplete)
	} else if !legacyCopyHasIncompleteScope(node) {
		return fmt.Errorf("%w: no incomplete fact", ErrAccessScopeIdentityIncomplete)
	}
	if node.AccessScopeState == basetypes.AccessScopeStateIncomplete {
		for _, boundary := range AccessScopes(node) {
			if boundary.Scope == basetypes.AccessScopeDirectorySubtree {
				if err := validateIndexedScopeRoot(boundary.Root); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// legacyCopyValidateScopeFacts freezes the copy-based validator for differential checks.
func legacyCopyValidateScopeFacts(node *basetypes.Node, indexed bool) error {
	boundaries := AccessScopes(node)
	seen := make(map[string]struct{}, len(boundaries))
	for _, boundary := range boundaries {
		if err := validateScopeShape(boundary); err != nil {
			return err
		}
		key := scopeKey(boundary)
		if _, exists := seen[key]; exists {
			return invalidAccessScopef("duplicate access scope %q", key)
		}
		seen[key] = struct{}{}
		if indexed && boundary.Scope == basetypes.AccessScopeDirectorySubtree && boundary.Root == "" {
			return invalidAccessScopef("directory subtree boundary has empty root")
		}
		if boundary.Scope == basetypes.AccessScopeDirectorySubtree {
			if indexed {
				if err := validateIndexedScopeRoot(boundary.Root); err != nil {
					return err
				}
			} else if _, err := NormalizeAccessScopeRoot(boundary.Root); err != nil {
				return err
			}
		} else if boundary.Root != "" {
			return invalidAccessScopef("access scope root is only valid for directory subtree scope")
		}
	}
	return nil
}

// legacyCopyHasIncompleteScope freezes the copy-based validator for differential checks.
func legacyCopyHasIncompleteScope(node *basetypes.Node) bool {
	for _, boundary := range AccessScopes(node) {
		if boundary.Scope != basetypes.AccessScopeUnrestricted && (boundary.Identity == "" || (boundary.Scope == basetypes.AccessScopeDirectorySubtree && boundary.Root == "")) {
			return true
		}
	}
	return false
}

// cloneAccessValidationNode preserves nil shapes when recording validation inputs.
func cloneAccessValidationNode(node *basetypes.Node) *basetypes.Node {
	if node == nil {
		return nil
	}
	copyNode := *node
	if node.AccessScopes != nil {
		copyNode.AccessScopes = make([]basetypes.AccessScopeFact, len(node.AccessScopes))
		copy(copyNode.AccessScopes, node.AccessScopes)
	}
	for index, fact := range node.AccessScopes {
		if fact.Grants != nil {
			copyNode.AccessScopes[index].Grants = make([]basetypes.AccessGrant, len(fact.Grants))
			copy(copyNode.AccessScopes[index].Grants, fact.Grants)
		}
	}
	return &copyNode
}

// accessValidationNode creates independent facts for validation scenarios.
func accessValidationNode(state basetypes.AccessScopeState, facts ...basetypes.AccessScopeFact) *basetypes.Node {
	return cloneAccessValidationNode(&basetypes.Node{AccessScopeState: state, AccessScopes: facts})
}

// TestAccessScopeReadValidationParity preserves complete errors and caller-owned facts.
func TestAccessScopeReadValidationParity(t *testing.T) {
	project := basetypes.AccessScopeFact{Scope: basetypes.AccessScopeProject, Identity: "project", Origin: basetypes.AccessScopeOriginDeclaration}
	incomplete := basetypes.AccessScopeFact{Scope: basetypes.AccessScopeAssembly, Origin: basetypes.AccessScopeOriginDeclaration}
	directory := basetypes.AccessScopeFact{Scope: basetypes.AccessScopeDirectorySubtree, Root: "src/internal", Identity: "project", Origin: basetypes.AccessScopeOriginContainer}
	granted := project
	granted.Grants = []basetypes.AccessGrant{{Identity: "friend", Origin: basetypes.AccessGrantOriginConfiguration}}
	blankGrant := project
	blankGrant.Grants = []basetypes.AccessGrant{{Identity: " ", Origin: basetypes.AccessGrantOriginDeclaration}}
	invalidGrant := project
	invalidGrant.Grants = []basetypes.AccessGrant{{Identity: "friend", Origin: "invalid"}}
	marker := directory
	marker.Root = basetypes.AccessRootCurrentModule
	noncanonicalRoot := directory
	noncanonicalRoot.Root = "./src/./internal"
	emptyRoot := directory
	emptyRoot.Root = ""
	unexpectedRoot := project
	unexpectedRoot.Root = "src"
	invalidScope := project
	invalidScope.Scope = basetypes.AccessScopeInvalid
	invalidOrigin := project
	invalidOrigin.Origin = "invalid"
	fileGrant := granted
	fileGrant.Scope = basetypes.AccessScopeFile
	for _, test := range []struct {
		name   string
		parsed bool
		node   *basetypes.Node
		want   error
	}{
		{name: "indexed nil", want: ErrAccessScopeInvalid},
		{name: "parsed nil", parsed: true, want: ErrAccessScopeInvalid},
		{name: "indexed missing state", node: accessValidationNode(""), want: ErrAccessScopeStateInvalid},
		{name: "indexed unknown state", node: accessValidationNode(basetypes.AccessScopeStateUnknown), want: ErrAccessScopeStateInvalid},
		{name: "indexed parsed state", node: accessValidationNode(basetypes.AccessScopeStateParsed), want: ErrAccessScopeStateInvalid},
		{name: "parsed missing state", parsed: true, node: accessValidationNode("")},
		{name: "parsed unknown state", parsed: true, node: accessValidationNode(basetypes.AccessScopeStateUnknown)},
		{name: "parsed state", parsed: true, node: accessValidationNode(basetypes.AccessScopeStateParsed)},
		{name: "parsed complete state", parsed: true, node: accessValidationNode(basetypes.AccessScopeStateComplete), want: ErrAccessScopeStateInvalid},
		{name: "complete nil facts", node: accessValidationNode(basetypes.AccessScopeStateComplete)},
		{name: "complete empty facts", node: &basetypes.Node{AccessScopeState: basetypes.AccessScopeStateComplete, AccessScopes: []basetypes.AccessScopeFact{}}},
		{name: "complete project", node: accessValidationNode(basetypes.AccessScopeStateComplete, project)},
		{name: "complete unrestricted", node: accessValidationNode(basetypes.AccessScopeStateComplete, basetypes.AccessScopeFact{Scope: basetypes.AccessScopeUnrestricted, Origin: basetypes.AccessScopeOriginDeclaration})},
		{name: "complete grants", node: accessValidationNode(basetypes.AccessScopeStateComplete, granted)},
		{name: "complete empty grants", node: accessValidationNode(basetypes.AccessScopeStateComplete, basetypes.AccessScopeFact{Scope: project.Scope, Identity: project.Identity, Origin: project.Origin, Grants: []basetypes.AccessGrant{}})},
		{name: "complete directory", node: accessValidationNode(basetypes.AccessScopeStateComplete, directory)},
		{name: "complete missing identity", node: accessValidationNode(basetypes.AccessScopeStateComplete, incomplete), want: ErrAccessScopeIdentityIncomplete},
		{name: "duplicate facts", node: accessValidationNode(basetypes.AccessScopeStateComplete, project, project), want: ErrAccessScopeInvalid},
		{name: "invalid scope", node: accessValidationNode(basetypes.AccessScopeStateComplete, invalidScope), want: ErrAccessScopeInvalid},
		{name: "invalid origin", node: accessValidationNode(basetypes.AccessScopeStateComplete, invalidOrigin), want: ErrAccessScopeInvalid},
		{name: "blank grant", node: accessValidationNode(basetypes.AccessScopeStateComplete, blankGrant), want: ErrAccessScopeInvalid},
		{name: "invalid grant origin", node: accessValidationNode(basetypes.AccessScopeStateComplete, invalidGrant), want: ErrAccessScopeInvalid},
		{name: "file grant", node: accessValidationNode(basetypes.AccessScopeStateComplete, fileGrant), want: ErrAccessScopeInvalid},
		{name: "unexpected root", node: accessValidationNode(basetypes.AccessScopeStateComplete, unexpectedRoot), want: ErrAccessScopeInvalid},
		{name: "empty directory root", node: accessValidationNode(basetypes.AccessScopeStateComplete, emptyRoot), want: ErrAccessScopeInvalid},
		{name: "noncanonical root", node: accessValidationNode(basetypes.AccessScopeStateComplete, noncanonicalRoot), want: ErrAccessScopeInvalid},
		{name: "unmaterialized root", node: accessValidationNode(basetypes.AccessScopeStateComplete, marker), want: ErrAccessScopeMarker},
		{name: "parsed noncanonical root", parsed: true, node: accessValidationNode(basetypes.AccessScopeStateParsed, noncanonicalRoot)},
		{name: "parsed root marker", parsed: true, node: accessValidationNode(basetypes.AccessScopeStateParsed, marker)},
		{name: "incomplete nil facts", node: accessValidationNode(basetypes.AccessScopeStateIncomplete), want: ErrAccessScopeIdentityIncomplete},
		{name: "incomplete empty facts", node: &basetypes.Node{AccessScopeState: basetypes.AccessScopeStateIncomplete, AccessScopes: []basetypes.AccessScopeFact{}}, want: ErrAccessScopeIdentityIncomplete},
		{name: "incomplete complete fact", node: accessValidationNode(basetypes.AccessScopeStateIncomplete, project), want: ErrAccessScopeIdentityIncomplete},
		{name: "incomplete identity", node: accessValidationNode(basetypes.AccessScopeStateIncomplete, incomplete)},
		{name: "incomplete directory", node: accessValidationNode(basetypes.AccessScopeStateIncomplete, incomplete, directory)},
		{name: "first boundary wins", node: accessValidationNode(basetypes.AccessScopeStateComplete, blankGrant, invalidScope), want: ErrAccessScopeInvalid},
		{name: "shape before identity", node: accessValidationNode(basetypes.AccessScopeStateComplete, incomplete, invalidScope), want: ErrAccessScopeInvalid},
	} {
		t.Run(test.name, func(t *testing.T) {
			check, legacy := ValidateIndexedAccessScopes, legacyCopyValidateIndexedAccessScopes
			if test.parsed {
				check, legacy = ValidateParsedAccessScopes, legacyCopyValidateParsedAccessScopes
			}
			before := cloneAccessValidationNode(test.node)
			want := legacy(cloneAccessValidationNode(test.node))
			got := check(test.node)
			if fmt.Sprint(got) != fmt.Sprint(want) {
				t.Fatalf("validation error = %v, want complete legacy error %v", got, want)
			}
			if test.want == nil && got != nil || test.want != nil && !errors.Is(got, test.want) {
				t.Fatalf("validation error = %v, want class %v", got, test.want)
			}
			if !reflect.DeepEqual(test.node, before) {
				t.Fatalf("validation changed caller-owned facts: got %#v, want %#v", test.node, before)
			}
		})
	}
}

// TestAccessScopeReadValidationRechecksMutations rejects stale facts after a successful check.
func TestAccessScopeReadValidationRechecksMutations(t *testing.T) {
	for _, parsed := range []bool{false, true} {
		t.Run(fmt.Sprint(parsed), func(t *testing.T) {
			check, state := ValidateIndexedAccessScopes, basetypes.AccessScopeState(basetypes.AccessScopeStateComplete)
			if parsed {
				check, state = ValidateParsedAccessScopes, basetypes.AccessScopeStateParsed
			}
			node := accessValidationNode(state, basetypes.AccessScopeFact{Scope: basetypes.AccessScopeProject, Identity: "project", Origin: basetypes.AccessScopeOriginDeclaration, Grants: []basetypes.AccessGrant{{Identity: "friend", Origin: basetypes.AccessGrantOriginConfiguration}}})
			if err := check(node); err != nil {
				t.Fatalf("initial validation failed: %v", err)
			}
			node.AccessScopes[0].Grants[0].Identity = " "
			if err := check(node); err == nil || err.Error() != "invalid access scope: access grant identity is empty" {
				t.Fatalf("changed grant error = %v", err)
			}
		})
	}
}

// TestAccessScopeValidationPreservesPublicCopies keeps setter and getter ownership after validation.
func TestAccessScopeValidationPreservesPublicCopies(t *testing.T) {
	facts := []basetypes.AccessScopeFact{{Scope: basetypes.AccessScopeProject, Identity: "project", Origin: basetypes.AccessScopeOriginDeclaration, Grants: []basetypes.AccessGrant{{Identity: "friend", Origin: basetypes.AccessGrantOriginConfiguration}}}}
	node := &basetypes.Node{AccessScopeState: basetypes.AccessScopeStateComplete}
	SetAccessScopes(node, facts)
	before := cloneAccessValidationNode(node)
	facts[0].Identity = "changed source"
	facts[0].Grants[0].Identity = "changed source grant"
	if err := ValidateIndexedAccessScopes(node); err != nil {
		t.Fatalf("independent facts rejected: %v", err)
	}
	returned := AccessScopes(node)
	returned[0].Identity = "changed return"
	returned[0].Grants[0].Identity = "changed return grant"
	if !reflect.DeepEqual(node, before) {
		t.Fatalf("public accessor shared facts: got %#v, want %#v", node, before)
	}
}

// BenchmarkAccessScopeReadValidation compares borrowed reads against the frozen copy-heavy validators.
func BenchmarkAccessScopeReadValidation(b *testing.B) {
	for _, test := range []struct {
		name   string
		parsed bool
		node   *basetypes.Node
	}{
		{name: "complete-empty", node: accessValidationNode(basetypes.AccessScopeStateComplete)},
		{name: "complete-grants", node: accessValidationNode(basetypes.AccessScopeStateComplete, basetypes.AccessScopeFact{Scope: basetypes.AccessScopeProject, Identity: "project", Origin: basetypes.AccessScopeOriginDeclaration, Grants: []basetypes.AccessGrant{{Identity: "friend", Origin: basetypes.AccessGrantOriginConfiguration}}})},
		{name: "incomplete", node: accessValidationNode(basetypes.AccessScopeStateIncomplete, basetypes.AccessScopeFact{Scope: basetypes.AccessScopeAssembly, Origin: basetypes.AccessScopeOriginDeclaration})},
		{name: "parsed-directory", parsed: true, node: accessValidationNode(basetypes.AccessScopeStateParsed, basetypes.AccessScopeFact{Scope: basetypes.AccessScopeDirectorySubtree, Root: "src/internal", Origin: basetypes.AccessScopeOriginContainer})},
	} {
		current, legacy := ValidateIndexedAccessScopes, legacyCopyValidateIndexedAccessScopes
		if test.parsed {
			current, legacy = ValidateParsedAccessScopes, legacyCopyValidateParsedAccessScopes
		}
		for _, implementation := range []struct {
			name  string
			check func(*basetypes.Node) error
		}{{name: "copy", check: legacy}, {name: "borrow", check: current}} {
			b.Run(test.name+"/"+implementation.name, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if err := implementation.check(test.node); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
