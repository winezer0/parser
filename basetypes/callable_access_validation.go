package basetypes

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// ErrAccessBoundaryInvalid identifies malformed boundary facts or roots.
var ErrAccessBoundaryInvalid = errors.New("invalid access boundary")

// ErrAccessBoundaryStateInvalid identifies a state that is not valid for the current validation stage.
var ErrAccessBoundaryStateInvalid = errors.New("invalid access boundary state")

// ErrAccessBoundaryIdentityIncomplete identifies a persisted boundary lacking required identity facts.
var ErrAccessBoundaryIdentityIncomplete = errors.New("incomplete access boundary identity")

// ErrAccessBoundaryMarker identifies a parser marker that was not materialized before indexing.
var ErrAccessBoundaryMarker = errors.New("unmaterialized access boundary marker")

// AccessBoundaryFingerprint returns a stable digest of normalized state and facts.
func AccessBoundaryFingerprint(node *Node) string {
	if node == nil {
		return ""
	}
	boundaries := cloneAccessBoundaries(node.AccessBoundaries)
	sort.Slice(boundaries, func(left, right int) bool { return boundaryKey(boundaries[left]) < boundaryKey(boundaries[right]) })
	for index := range boundaries {
		boundaries[index].Grants = normalizeAccessGrants(boundaries[index].Grants)
	}
	payload, _ := json.Marshal(struct {
		State      AccessBoundaryState  `json:"state"`
		Boundaries []AccessBoundaryFact `json:"boundaries"`
	}{State: node.AccessBoundaryState, Boundaries: boundaries})
	digest := sha256.Sum256(payload)
	return hex.EncodeToString(digest[:])
}

// NormalizeAccessBoundaries trims, deduplicates, and deterministically orders access facts.
func NormalizeAccessBoundaries(node *Node) error {
	if node == nil {
		return fmt.Errorf("%w: node is nil", ErrAccessBoundaryInvalid)
	}
	boundaries := AccessBoundaries(node)
	merged := make(map[string]AccessBoundaryFact, len(boundaries))
	for index := range boundaries {
		boundary := &boundaries[index]
		boundary.Root = strings.TrimSpace(strings.ReplaceAll(boundary.Root, "\\", "/"))
		boundary.Identity = strings.TrimSpace(boundary.Identity)
		if err := validateGrantInput(boundary.Grants); err != nil {
			return err
		}
		if boundary.Scope == AccessScopeDirectorySubtree {
			root, err := NormalizeAccessBoundaryRoot(boundary.Root)
			if err != nil {
				return err
			}
			boundary.Root = root
		} else if boundary.Root != "" {
			return fmt.Errorf("access boundary root is only valid for directory subtree scope")
		}
		boundary.Grants = normalizeAccessGrants(boundary.Grants)
		if err := validateBoundaryShape(*boundary); err != nil {
			return err
		}
		key := boundaryKey(*boundary)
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
		return boundaryKey(boundaries[left]) < boundaryKey(boundaries[right])
	})
	SetAccessBoundaries(node, boundaries)
	return nil
}

// ValidateParsedAccessBoundaries validates parser output before index identities are known.
func ValidateParsedAccessBoundaries(node *Node) error {
	if node == nil {
		return fmt.Errorf("%w: node is nil", ErrAccessBoundaryInvalid)
	}
	if node.AccessBoundaryState != AccessBoundaryStateParsed && node.AccessBoundaryState != AccessBoundaryStateUnknown && node.AccessBoundaryState != "" {
		return fmt.Errorf("%w: parsed state %q", ErrAccessBoundaryStateInvalid, node.AccessBoundaryState)
	}
	return validateBoundaryFacts(node, false)
}

// ValidateIndexedAccessBoundaries validates facts that are eligible for persistence.
func ValidateIndexedAccessBoundaries(node *Node) error {
	if node == nil {
		return fmt.Errorf("%w: node is nil", ErrAccessBoundaryInvalid)
	}
	if node.AccessBoundaryState != AccessBoundaryStateComplete && node.AccessBoundaryState != AccessBoundaryStateIncomplete {
		return fmt.Errorf("%w: indexed state %q", ErrAccessBoundaryStateInvalid, node.AccessBoundaryState)
	}
	if err := validateBoundaryFacts(node, true); err != nil {
		return err
	}
	if node.AccessBoundaryState == AccessBoundaryStateComplete {
		for _, boundary := range AccessBoundaries(node) {
			if boundary.Scope != AccessScopeUnrestricted && (boundary.Identity == "" || (boundary.Scope == AccessScopeDirectorySubtree && boundary.Root == "")) {
				return fmt.Errorf("%w: %s", ErrAccessBoundaryIdentityIncomplete, boundaryKey(boundary))
			}
		}
	} else if len(AccessBoundaries(node)) == 0 {
		return fmt.Errorf("%w: no fact", ErrAccessBoundaryIdentityIncomplete)
	} else if !hasIncompleteBoundary(node) {
		return fmt.Errorf("%w: no incomplete fact", ErrAccessBoundaryIdentityIncomplete)
	}
	if node.AccessBoundaryState == AccessBoundaryStateIncomplete {
		for _, boundary := range AccessBoundaries(node) {
			if boundary.Scope == AccessScopeDirectorySubtree {
				if err := validateIndexedBoundaryRoot(boundary.Root); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func validateBoundaryFacts(node *Node, indexed bool) error {
	boundaries := AccessBoundaries(node)
	seen := make(map[string]struct{}, len(boundaries))
	for _, boundary := range boundaries {
		if err := validateBoundaryShape(boundary); err != nil {
			return err
		}
		key := boundaryKey(boundary)
		if _, exists := seen[key]; exists {
			return fmt.Errorf("duplicate access boundary %q", key)
		}
		seen[key] = struct{}{}
		if indexed && boundary.Scope == AccessScopeDirectorySubtree && boundary.Root == "" {
			return fmt.Errorf("directory subtree boundary has empty root")
		}
		if boundary.Scope == AccessScopeDirectorySubtree {
			if indexed {
				if err := validateIndexedBoundaryRoot(boundary.Root); err != nil {
					return err
				}
			} else if _, err := NormalizeAccessBoundaryRoot(boundary.Root); err != nil {
				return err
			}
		} else if boundary.Root != "" {
			return fmt.Errorf("access boundary root is only valid for directory subtree scope")
		}
	}
	return nil
}

func validateBoundaryShape(boundary AccessBoundaryFact) error {
	switch boundary.Scope {
	case AccessScopeUnrestricted, AccessScopeFile, AccessScopePackage, AccessScopeModule, AccessScopeProject,
		AccessScopeCompilationModule, AccessScopeAssembly, AccessScopeCrate, AccessScopeDirectorySubtree:
	default:
		return fmt.Errorf("invalid access boundary scope %q", boundary.Scope)
	}
	if boundary.Origin != AccessBoundaryOriginDeclaration && boundary.Origin != AccessBoundaryOriginContainer {
		return fmt.Errorf("invalid access boundary origin %q", boundary.Origin)
	}
	if len(boundary.Grants) > 0 && (boundary.Scope == AccessScopeFile || boundary.Scope == AccessScopeDirectorySubtree) {
		return fmt.Errorf("grants are not supported for %s boundaries", boundary.Scope)
	}
	for _, grant := range boundary.Grants {
		if strings.TrimSpace(grant.Identity) == "" {
			return fmt.Errorf("access grant identity is empty")
		}
		if grant.Origin != AccessGrantOriginDeclaration && grant.Origin != AccessGrantOriginConfiguration {
			return fmt.Errorf("invalid access grant origin %q", grant.Origin)
		}
	}
	return nil
}

// NormalizeAccessBoundaryRoot canonicalizes a project-relative boundary root.
func NormalizeAccessBoundaryRoot(value string) (string, error) {
	value = strings.TrimSpace(strings.ReplaceAll(value, "\\", "/"))
	if value == "" {
		return "", fmt.Errorf("directory subtree boundary root is empty")
	}
	if isAccessRootMarker(value) {
		return normalizeAccessRootMarker(value)
	}
	if strings.HasPrefix(value, "/") || strings.HasPrefix(value, "//") || isWindowsAbsolutePath(value) {
		return "", fmt.Errorf("directory subtree boundary root %q is absolute", value)
	}
	parts := strings.Split(value, "/")
	clean := make([]string, 0, len(parts))
	for _, part := range parts {
		switch part {
		case "", ".":
			continue
		case "..":
			return "", fmt.Errorf("directory subtree boundary root %q contains parent path", value)
		default:
			clean = append(clean, part)
		}
	}
	if len(clean) == 0 {
		return ".", nil
	}
	return strings.Join(clean, "/"), nil
}

func validateIndexedBoundaryRoot(root string) error {
	if isAccessRootMarker(root) {
		return fmt.Errorf("%w: directory subtree boundary root %q", ErrAccessBoundaryMarker, root)
	}
	normalized, err := NormalizeAccessBoundaryRoot(root)
	if err != nil {
		return err
	}
	if normalized != root {
		return fmt.Errorf("directory subtree boundary root %q is not normalized", root)
	}
	return nil
}

func validateGrantInput(grants []AccessGrant) error {
	for _, grant := range grants {
		if strings.TrimSpace(grant.Identity) == "" {
			return fmt.Errorf("access grant identity is empty")
		}
		if grant.Origin != AccessGrantOriginDeclaration && grant.Origin != AccessGrantOriginConfiguration {
			return fmt.Errorf("invalid access grant origin %q", grant.Origin)
		}
	}
	return nil
}

func isAccessRootMarker(value string) bool {
	return value == AccessRootCurrentModule || value == AccessRootParentModule ||
		strings.HasPrefix(value, AccessRootCratePrefix) || strings.HasPrefix(value, AccessRootCurrentPrefix) || strings.HasPrefix(value, AccessRootParentPrefix)
}

func normalizeAccessRootMarker(value string) (string, error) {
	switch {
	case value == AccessRootCurrentModule, value == AccessRootParentModule:
		return value, nil
	case strings.HasPrefix(value, AccessRootCratePrefix), strings.HasPrefix(value, AccessRootCurrentPrefix), strings.HasPrefix(value, AccessRootParentPrefix):
		prefix, payload := splitAccessRootMarker(value)
		if payload == "" {
			return "", fmt.Errorf("access root marker %q has empty path", value)
		}
		normalized, err := NormalizeAccessBoundaryRoot(payload)
		if err != nil || normalized == "." {
			if err != nil {
				return "", err
			}
			return "", fmt.Errorf("access root marker %q has invalid path", value)
		}
		return prefix + normalized, nil
	default:
		return "", fmt.Errorf("unknown access root marker %q", value)
	}
}

func splitAccessRootMarker(value string) (string, string) {
	for _, prefix := range []string{AccessRootCratePrefix, AccessRootCurrentPrefix, AccessRootParentPrefix} {
		if strings.HasPrefix(value, prefix) {
			return prefix, strings.TrimPrefix(value, prefix)
		}
	}
	return "", value
}

func isWindowsAbsolutePath(value string) bool {
	return len(value) >= 3 && ((value[0] >= 'a' && value[0] <= 'z') || (value[0] >= 'A' && value[0] <= 'Z')) && value[1] == ':' && value[2] == '/'
}

func normalizeAccessGrants(grants []AccessGrant) []AccessGrant {
	seen := make(map[string]struct{}, len(grants))
	result := make([]AccessGrant, 0, len(grants))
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

func boundaryKey(boundary AccessBoundaryFact) string {
	return strings.Join([]string{string(boundary.Scope), boundary.Root, boundary.Identity, string(boundary.Origin)}, "\x00")
}

func hasIncompleteBoundary(node *Node) bool {
	for _, boundary := range AccessBoundaries(node) {
		if boundary.Scope != AccessScopeUnrestricted && (boundary.Identity == "" || (boundary.Scope == AccessScopeDirectorySubtree && boundary.Root == "")) {
			return true
		}
	}
	return false
}
