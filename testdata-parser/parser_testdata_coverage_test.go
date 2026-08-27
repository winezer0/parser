package testparser

import (
	"testing"
)

// TestBasedemoProjects verifies every shared easy fixture file.
func TestBasedemoProjects(t *testing.T) {
	for _, project := range basedemoProjectSpecs() {
		project := project
		t.Run(project.name, func(t *testing.T) {
			walkTestdata(t, parserEasyLanguage(project.name))
		})
	}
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
	registry := newTestRegistry(t)
	for _, project := range projects {
		project := project
		t.Run(project.name, func(t *testing.T) {
			root := parserFixtureRoot(fixtureRoot, project.name)
			assertProjectFiles(t, registry, root, project)
		})
	}
}
