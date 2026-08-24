package testparser

import (
	"path/filepath"
	"testing"
)

// TestBasedemoProjects verifies every basedemo file and its core extracted symbols.
func TestBasedemoProjects(t *testing.T) {
	testFixtureProjects(t, "basedemo", basedemoProjectSpecs())
}

// TestFulldemoProjects verifies every fulldemo file and its feature-specific symbols.
func TestFulldemoProjects(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping full-demo project fixtures in short mode")
	}
	testFixtureProjects(t, "fulldemo", fulldemoProjectSpecs())
}

// testFixtureProjects parses each expected fixture file and applies its exact coverage contract.
func testFixtureProjects(t *testing.T, fixtureRoot string, projects []projectSpec) {
	registry := newTestRegistry()
	for _, project := range projects {
		project := project
		t.Run(project.name, func(t *testing.T) {
			root := filepath.Join("..", "testdata", fixtureRoot, project.name)
			assertProjectFiles(t, registry, root, project)
		})
	}
}
