package jsts

import "testing"

func TestDetectJSTSTestRunner_Vitest(t *testing.T) {
	got := DetectJSTSTestRunner("test/app.test.ts", nil, []string{"vitest"})
	if got != "vitest" {
		t.Fatalf("expected vitest, got %q", got)
	}
}

func TestDetectJSTSTestRunner_Jest(t *testing.T) {
	got := DetectJSTSTestRunner("test/app.test.ts", nil, []string{"jest"})
	if got != "jest" {
		t.Fatalf("expected jest, got %q", got)
	}
}

func TestDetectJSTSTestRunner_BunTest(t *testing.T) {
	got := DetectJSTSTestRunner("test/app.test.ts", nil, []string{"bun:test"})
	if got != "bun-test" {
		t.Fatalf("expected bun-test, got %q", got)
	}
}

func TestDetectJSTSTestRunner_Playwright(t *testing.T) {
	got := DetectJSTSTestRunner("test/app.spec.ts", nil, []string{"@playwright/test"})
	if got != "playwright" {
		t.Fatalf("expected playwright, got %q", got)
	}
}

func TestDetectJSTSTestRunner_Cypress(t *testing.T) {
	got := DetectJSTSTestRunner("cypress/e2e/app.cy.ts", nil, []string{"cypress"})
	if got != "cypress" {
		t.Fatalf("expected cypress, got %q", got)
	}
}

func TestDetectJSTSTestRunner_NodeTest(t *testing.T) {
	got := DetectJSTSTestRunner("test/app.test.ts", nil, []string{"node:test"})
	if got != "node-test" {
		t.Fatalf("expected node-test, got %q", got)
	}
}

func TestDetectJSTSTestRunner_Mocha(t *testing.T) {
	got := DetectJSTSTestRunner("test/app.test.ts", nil, []string{"mocha"})
	if got != "mocha" {
		t.Fatalf("expected mocha, got %q", got)
	}
}

func TestDetectJSTSTestRunner_MochaTDD_NoImport(t *testing.T) {
	src := []byte("suite('array', function() {\n\ttest('size', function() { })\n})")
	got := DetectJSTSTestRunner("test/arrayTdd.js", src, nil)
	if got != "mocha" {
		t.Fatalf("expected mocha (TDD), got %q", got)
	}
}

func TestDetectJSTSTestRunner_NoSignal(t *testing.T) {
	got := DetectJSTSTestRunner("src/foo.test.ts", nil, nil)
	if got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
}

func TestDetectJSTSTestRunner_EmptyPath(t *testing.T) {
	if got := DetectJSTSTestRunner("", nil, nil); got != "" {
		t.Fatalf("expected empty for empty path, got %q", got)
	}
}
