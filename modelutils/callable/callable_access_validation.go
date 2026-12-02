package callable

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/winezer0/parser/basetypes"

	"github.com/winezer0/parser/contenthash"
)

// ErrAccessScopeInvalid identifies malformed boundary facts or roots.
var ErrAccessScopeInvalid = errors.New("invalid access scope")

// ErrAccessScopeStateInvalid identifies a state that is not valid for the current validation stage.
var ErrAccessScopeStateInvalid = errors.New("invalid access scope state")

// ErrAccessScopeIdentityIncomplete identifies a persisted boundary lacking required identity facts.
var ErrAccessScopeIdentityIncomplete = errors.New("incomplete access scope identity")

// ErrAccessScopeMarker identifies a parser marker that was not materialized before indexing.
var ErrAccessScopeMarker = errors.New("unmaterialized access scope marker")

// AccessScopeFingerprint returns a stable digest of normalized state and facts.
func AccessScopeFingerprint(node *basetypes.Node) string {
	if node == nil {
		return ""
	}
	boundaries := cloneAccessScopes(node.AccessScopes)
	sort.Slice(boundaries, func(left, right int) bool { return scopeKey(boundaries[left]) < scopeKey(boundaries[right]) })
	for index := range boundaries {
		boundaries[index].Grants = normalizeAccessGrants(boundaries[index].Grants)
	}
	payload, _ := json.Marshal(struct {
		State      basetypes.AccessScopeState  `json:"state"`
		Boundaries []basetypes.AccessScopeFact `json:"boundaries"`
	}{State: node.AccessScopeState, Boundaries: boundaries})
	return contenthash.FullHex(payload)
}

// NormalizeAccessScopes trims, deduplicates, and deterministically orders access facts.
func NormalizeAccessScopes(node *basetypes.Node) error {
	if node == nil {
		return fmt.Errorf("%w: node is nil", ErrAccessScopeInvalid)
	}
	boundaries := AccessScopes(node)
	merged := make(map[string]basetypes.AccessScopeFact, len(boundaries))
	for index := range boundaries {
		boundary := &boundaries[index]
		boundary.Root = strings.TrimSpace(strings.ReplaceAll(boundary.Root, "\\", "/"))
		boundary.Identity = strings.TrimSpace(boundary.Identity)
		if err := validateGrantInput(boundary.Grants); err != nil {
			return err
		}
		if boundary.Scope == basetypes.AccessScopeDirectorySubtree {
			root, err := NormalizeAccessScopeRoot(boundary.Root)
			if err != nil {
				return err
			}
			boundary.Root = root
		} else if boundary.Root != "" {
			return invalidAccessScopef("access scope root is only valid for directory subtree scope")
		}
		boundary.Grants = normalizeAccessGrants(boundary.Grants)
		if err := validateScopeShape(*boundary); err != nil {
			return err
		}
		key := scopeKey(*boundary)
		if existing, ok := merged[key]; ok {
			existing.Grants = normalizeAccessGrants(append(existing.Grants, boundary.Grants...))
			merged[key] = existing
			continue
		}
		merged[key] = *boundary
	}
	boundaries = boundaries[:0]
	for _, boundary := range merged {
		boundaries = append(boundaries, boundary)
	}
	sort.Slice(boundaries, func(left, right int) bool {
		return scopeKey(boundaries[left]) < scopeKey(boundaries[right])
	})
	SetAccessScopes(node, boundaries)
	return nil
}

// ValidateParsedAccessScopes validates parser output before index identities are known.
func ValidateParsedAccessScopes(node *basetypes.Node) error {
	if node == nil {
		return fmt.Errorf("%w: node is nil", ErrAccessScopeInvalid)
	}
	if node.AccessScopeState != basetypes.AccessScopeStateParsed && node.AccessScopeState != basetypes.AccessScopeStateUnknown && node.AccessScopeState != "" {
		return fmt.Errorf("%w: parsed state %q", ErrAccessScopeStateInvalid, node.AccessScopeState)
	}
	return validateScopeFacts(node, false)
}

// ValidateIndexedAccessScopes validates facts that are eligible for persistence.
func ValidateIndexedAccessScopes(node *basetypes.Node) error {
	if node == nil {
		return fmt.Errorf("%w: node is nil", ErrAccessScopeInvalid)
	}
	if node.AccessScopeState != basetypes.AccessScopeStateComplete && node.AccessScopeState != basetypes.AccessScopeStateIncomplete {
		return fmt.Errorf("%w: indexed state %q", ErrAccessScopeStateInvalid, node.AccessScopeState)
	}
	if err := validateScopeFacts(node, true); err != nil {
		return err
	}
	if node.AccessScopeState == basetypes.AccessScopeStateComplete {
		for _, boundary := range node.AccessScopes {
			if boundary.Scope != basetypes.AccessScopeUnrestricted && (boundary.Identity == "" || (boundary.Scope == basetypes.AccessScopeDirectorySubtree && boundary.Root == "")) {
				return fmt.Errorf("%w: %s", ErrAccessScopeIdentityIncomplete, scopeKey(boundary))
			}
		}
	} else if len(node.AccessScopes) == 0 {
		return fmt.Errorf("%w: no fact", ErrAccessScopeIdentityIncomplete)
	} else if !hasIncompleteScope(node) {
		return fmt.Errorf("%w: no incomplete fact", ErrAccessScopeIdentityIncomplete)
	}
	if node.AccessScopeState == basetypes.AccessScopeStateIncomplete {
		for _, boundary := range node.AccessScopes {
			if boundary.Scope == basetypes.AccessScopeDirectorySubtree {
				if err := validateIndexedScopeRoot(boundary.Root); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func validateScopeFacts(node *basetypes.Node, indexed bool) error {
	if node == nil {
		return nil
	}
	// Validation borrows facts without mutating or retaining them.
	boundaries := node.AccessScopes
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

func validateScopeShape(boundary basetypes.AccessScopeFact) error {
	switch boundary.Scope {
	case basetypes.AccessScopeUnrestricted, basetypes.AccessScopeFile, basetypes.AccessScopePackage, basetypes.AccessScopeModule, basetypes.AccessScopeProject,
		basetypes.AccessScopeCompilationModule, basetypes.AccessScopeAssembly, basetypes.AccessScopeCrate, basetypes.AccessScopeDirectorySubtree:
	default:
		return invalidAccessScopef("invalid access scope scope %q", boundary.Scope)
	}
	if boundary.Origin != basetypes.AccessScopeOriginDeclaration && boundary.Origin != basetypes.AccessScopeOriginContainer {
		return invalidAccessScopef("invalid access scope origin %q", boundary.Origin)
	}
	if len(boundary.Grants) > 0 && (boundary.Scope == basetypes.AccessScopeFile || boundary.Scope == basetypes.AccessScopeDirectorySubtree) {
		return invalidAccessScopef("grants are not supported for %s boundaries", boundary.Scope)
	}
	for _, grant := range boundary.Grants {
		if strings.TrimSpace(grant.Identity) == "" {
			return invalidAccessScopef("access grant identity is empty")
		}
		if grant.Origin != basetypes.AccessGrantOriginDeclaration && grant.Origin != basetypes.AccessGrantOriginConfiguration {
			return invalidAccessScopef("invalid access grant origin %q", grant.Origin)
		}
	}
	return nil
}

// NormalizeAccessScopeRoot canonicalizes a project-relative boundary root.
func NormalizeAccessScopeRoot(value string) (string, error) {
	value = strings.TrimSpace(strings.ReplaceAll(value, "\\", "/"))
	if value == "" {
		return "", invalidAccessScopef("directory subtree boundary root is empty")
	}
	if isAccessRootMarker(value) {
		return normalizeAccessRootMarker(value)
	}
	if strings.HasPrefix(value, "/") || strings.HasPrefix(value, "//") || isWindowsAbsolutePath(value) {
		return "", invalidAccessScopef("directory subtree boundary root %q is absolute", value)
	}
	parts := strings.Split(value, "/")
	clean := make([]string, 0, len(parts))
	for _, part := range parts {
		switch part {
		case "", ".":
			continue
		case "..":
			return "", invalidAccessScopef("directory subtree boundary root %q contains parent path", value)
		default:
			clean = append(clean, part)
		}
	}
	if len(clean) == 0 {
		return ".", nil
	}
	return strings.Join(clean, "/"), nil
}

func validateIndexedScopeRoot(root string) error {
	if isAccessRootMarker(root) {
		return fmt.Errorf("%w: directory subtree boundary root %q", ErrAccessScopeMarker, root)
	}
	normalized, err := NormalizeAccessScopeRoot(root)
	if err != nil {
		return err
	}
	if normalized != root {
		return invalidAccessScopef("directory subtree boundary root %q is not normalized", root)
	}
	return nil
}

func validateGrantInput(grants []basetypes.AccessGrant) error {
	for _, grant := range grants {
		if strings.TrimSpace(grant.Identity) == "" {
			return invalidAccessScopef("access grant identity is empty")
		}
		if grant.Origin != basetypes.AccessGrantOriginDeclaration && grant.Origin != basetypes.AccessGrantOriginConfiguration {
			return invalidAccessScopef("invalid access grant origin %q", grant.Origin)
		}
	}
	return nil
}

func isAccessRootMarker(value string) bool {
	return value == basetypes.AccessRootCurrentModule || value == basetypes.AccessRootParentModule ||
		strings.HasPrefix(value, basetypes.AccessRootCratePrefix) || strings.HasPrefix(value, basetypes.AccessRootCurrentPrefix) || strings.HasPrefix(value, basetypes.AccessRootParentPrefix)
}

func normalizeAccessRootMarker(value string) (string, error) {
	switch {
	case value == basetypes.AccessRootCurrentModule, value == basetypes.AccessRootParentModule:
		return value, nil
	case strings.HasPrefix(value, basetypes.AccessRootCratePrefix), strings.HasPrefix(value, basetypes.AccessRootCurrentPrefix), strings.HasPrefix(value, basetypes.AccessRootParentPrefix):
		prefix, payload := splitAccessRootMarker(value)
		if payload == "" {
			return "", invalidAccessScopef("access root marker %q has empty path", value)
		}
		normalized, err := NormalizeAccessScopeRoot(payload)
		if err != nil || normalized == "." {
			if err != nil {
				return "", err
			}
			return "", invalidAccessScopef("access root marker %q has invalid path", value)
		}
		return prefix + normalized, nil
	default:
		return "", invalidAccessScopef("unknown access root marker %q", value)
	}
}

func invalidAccessScopef(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrAccessScopeInvalid, fmt.Sprintf(format, args...))
}

func splitAccessRootMarker(value string) (string, string) {
	for _, prefix := range []string{basetypes.AccessRootCratePrefix, basetypes.AccessRootCurrentPrefix, basetypes.AccessRootParentPrefix} {
		if strings.HasPrefix(value, prefix) {
			return prefix, strings.TrimPrefix(value, prefix)
		}
	}
	return "", value
}

func isWindowsAbsolutePath(value string) bool {
	return len(value) >= 3 && ((value[0] >= 'a' && value[0] <= 'z') || (value[0] >= 'A' && value[0] <= 'Z')) && value[1] == ':' && value[2] == '/'
}

func normalizeAccessGrants(grants []basetypes.AccessGrant) []basetypes.AccessGrant {
	seen := make(map[string]struct{}, len(grants))
	result := make([]basetypes.AccessGrant, 0, len(grants))
	for _, grant := range grants {
		grant.Identity = strings.TrimSpace(grant.Identity)
		key := string(grant.Origin) + "\x00" + grant.Identity
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, grant)
	}
	sort.Slice(result, func(left, right int) bool {
		if result[left].Origin != result[right].Origin {
			return result[left].Origin < result[right].Origin
		}
		return result[left].Identity < result[right].Identity
	})
	return result
}

func scopeKey(boundary basetypes.AccessScopeFact) string {
	return strings.Join([]string{string(boundary.Scope), boundary.Root, boundary.Identity, string(boundary.Origin)}, "\x00")
}

func hasIncompleteScope(node *basetypes.Node) bool {
	if node == nil {
		return false
	}
	for _, boundary := range node.AccessScopes {
		if boundary.Scope != basetypes.AccessScopeUnrestricted && (boundary.Identity == "" || (boundary.Scope == basetypes.AccessScopeDirectorySubtree && boundary.Root == "")) {
			return true
		}
	}
	return false
}
