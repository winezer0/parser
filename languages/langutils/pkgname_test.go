package langutils

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"

	// 各语言语法库，用于 AST 解析测试
	"github.com/winezer0/parser/tsitter/cpp"
	"github.com/winezer0/parser/tsitter/csharp"
	"github.com/winezer0/parser/tsitter/golang"
	"github.com/winezer0/parser/tsitter/java"
	"github.com/winezer0/parser/tsitter/kotlin"
	"github.com/winezer0/parser/tsitter/php"
)

// parseHelper 解析源码并返回 AST 根节点
func parseHelper(t *testing.T, src []byte, lang *sitter.Language) *sitter.Node {
	t.Helper()
	tree, err := prequery.ParseFile(src, lang)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	t.Cleanup(tree.Close)
	root := tree.RootNode()
	if root == nil {
		t.Fatal("root is nil")
	}
	return root
}

// pathCases 是所有基于文件路径推导的测试用例
type pathCase struct {
	name     string
	filePath string
	language string
	want     string
}

// astCase 是所有基于 AST 推导的测试用例
type astCase struct {
	name     string
	src      []byte
	language string
	filePath string
	lang     *sitter.Language
	want     string
}

// ==================== 文件路径推导策略 ====================

func TestDerivePackageName_PathBased(t *testing.T) {
	cases := []pathCase{
		// TypeScript
		{name: "TS root dir", filePath: "test.ts", language: basetypes.LanguageTypeScript, want: ""},
		{name: "TS one level", filePath: "src/test.ts", language: basetypes.LanguageTypeScript, want: "src"},
		{name: "TS nested", filePath: "src/utils/helpers.ts", language: basetypes.LanguageTypeScript, want: "src.utils"},
		{name: "TS deep", filePath: "a/b/c/d/test.ts", language: basetypes.LanguageTypeScript, want: "a.b.c.d"},
		{name: "TS with ./ prefix", filePath: "./src/test.ts", language: basetypes.LanguageTypeScript, want: "src"},
		{name: "TS absolute path", filePath: "/home/project/src/test.ts", language: basetypes.LanguageTypeScript, want: "home.project.src"},

		// JavaScript（与 TS 逻辑相同）
		{name: "JS nested", filePath: "lib/components/button.js", language: basetypes.LanguageJavaScript, want: "lib.components"},
		{name: "JS root", filePath: "index.js", language: basetypes.LanguageJavaScript, want: ""},

		// Rust
		{name: "Rust nested", filePath: "src/commands/mod.rs", language: basetypes.LanguageRust, want: "src.commands"},
		{name: "Rust root", filePath: "lib.rs", language: basetypes.LanguageRust, want: ""},

		// Python 非 __init__（目录路径，不含文件名）
		{name: "Python nested", filePath: "app/models/user.py", language: basetypes.LanguagePython, want: "app.models"},
		{name: "Python one level", filePath: "app/models.py", language: basetypes.LanguagePython, want: "app"},
		{name: "Python root", filePath: "test.py", language: basetypes.LanguagePython, want: ""},

		// Python __init__.py（返回所在目录的包路径）
		{name: "Python __init__ one level", filePath: "app/__init__.py", language: basetypes.LanguagePython, want: "app"},
		{name: "Python __init__ nested", filePath: "app/models/__init__.py", language: basetypes.LanguagePython, want: "app.models"},
		{name: "Python __init__ deep", filePath: "a/b/c/__init__.py", language: basetypes.LanguagePython, want: "a.b.c"},

		// C（无包概念）
		{name: "C no package", filePath: "main.c", language: basetypes.LanguageC, want: ""},
		{name: "C nested", filePath: "src/util.c", language: basetypes.LanguageC, want: ""},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := DerivePackageName(c.filePath, c.language, nil, nil)
			if got != c.want {
				t.Errorf("DerivePackageName(%q, %q, ...) = %q, want %q", c.filePath, c.language, got, c.want)
			}
		})
	}
}

// ==================== AST 推导策略 ====================

func TestDerivePackageName_Go(t *testing.T) {
	cases := []astCase{
		{name: "simple package", src: []byte("package main\nfunc main() {}\n"), want: "main"},
		{name: "named package", src: []byte("package mylib\nvar X int\n"), want: "mylib"},
		{name: "no package clause", src: []byte("// just a comment\n"), want: ""},
	}
	for _, c := range cases {
		c.language, c.lang, c.filePath = basetypes.LanguageGo, golang.GetLanguage(), "test.go"
		t.Run(c.name, func(t *testing.T) {
			root := parseHelper(t, c.src, c.lang)
			got := DerivePackageName(c.filePath, c.language, root, c.src)
			if got != c.want {
				t.Errorf("Go DerivePackageName = %q, want %q", got, c.want)
			}
		})
	}
}

func TestDerivePackageName_PHP(t *testing.T) {
	lang := php.GetLanguage()
	cases := []astCase{
		{name: "namespace", src: []byte("<?php\nnamespace App\\Services;\nclass User {}\n"), want: "App\\Services"},
		{name: "no namespace", src: []byte("<?php\nclass User {}\n"), want: ""},
	}
	for _, c := range cases {
		c.language, c.lang, c.filePath = basetypes.LanguagePHP, lang, "test.php"
		t.Run(c.name, func(t *testing.T) {
			root := parseHelper(t, c.src, c.lang)
			got := DerivePackageName(c.filePath, c.language, root, c.src)
			if got != c.want {
				t.Errorf("PHP DerivePackageName = %q, want %q", got, c.want)
			}
		})
	}
}

func TestDerivePackageName_Java(t *testing.T) {
	lang := java.GetLanguage()
	cases := []astCase{
		{name: "simple package", src: []byte("package com.example;\nclass App {}\n"), want: "com.example"},
		{name: "no package", src: []byte("class App {}\n"), want: ""},
	}
	for _, c := range cases {
		c.language, c.lang, c.filePath = basetypes.LanguageJava, lang, "App.java"
		t.Run(c.name, func(t *testing.T) {
			root := parseHelper(t, c.src, c.lang)
			got := DerivePackageName(c.filePath, c.language, root, c.src)
			if got != c.want {
				t.Errorf("Java DerivePackageName = %q, want %q", got, c.want)
			}
		})
	}
}

func TestDerivePackageName_Kotlin(t *testing.T) {
	lang := kotlin.GetLanguage()
	cases := []astCase{
		{name: "package decl", src: []byte("package com.example\nfun main() {}\n"), want: "com.example"},
		{name: "no package", src: []byte("fun main() {}\n"), want: ""},
	}
	for _, c := range cases {
		c.language, c.lang, c.filePath = basetypes.LanguageKotlin, lang, "main.kt"
		t.Run(c.name, func(t *testing.T) {
			root := parseHelper(t, c.src, c.lang)
			got := DerivePackageName(c.filePath, c.language, root, c.src)
			if got != c.want {
				t.Errorf("Kotlin DerivePackageName = %q, want %q", got, c.want)
			}
		})
	}
}

func TestDerivePackageName_CSharp(t *testing.T) {
	lang := csharp.GetLanguage()
	cases := []astCase{
		{name: "namespace", src: []byte("namespace MyApp.Models { class User {} }\n"), want: "MyApp.Models"},
		{name: "no namespace", src: []byte("class User {}\n"), want: ""},
	}
	for _, c := range cases {
		c.language, c.lang, c.filePath = basetypes.LanguageCSharp, lang, "test.cs"
		t.Run(c.name, func(t *testing.T) {
			root := parseHelper(t, c.src, c.lang)
			got := DerivePackageName(c.filePath, c.language, root, c.src)
			if got != c.want {
				t.Errorf("C# DerivePackageName = %q, want %q", got, c.want)
			}
		})
	}
}

func TestDerivePackageName_Cpp(t *testing.T) {
	lang := cpp.GetLanguage()
	cases := []astCase{
		{name: "namespace", src: []byte("namespace mylib { int x; }\n"), want: "mylib"},
		{name: "no namespace", src: []byte("int x;\n"), want: ""},
	}
	for _, c := range cases {
		c.language, c.lang, c.filePath = basetypes.LanguageCpp, lang, "test.cpp"
		t.Run(c.name, func(t *testing.T) {
			root := parseHelper(t, c.src, c.lang)
			got := DerivePackageName(c.filePath, c.language, root, c.src)
			if got != c.want {
				t.Errorf("C++ DerivePackageName = %q, want %q", got, c.want)
			}
		})
	}
}

// ==================== 边界情况 ====================

func TestDerivePackageName_EdgeCases(t *testing.T) {
	cases := []struct {
		name     string
		filePath string
		language string
		want     string
	}{
		// 未知语言 → 空
		{name: "unknown language", filePath: "test.xyz", language: "unknown", want: ""},
		// 空路径
		{name: "empty path TS", filePath: "", language: basetypes.LanguageTypeScript, want: ""},
		{name: "empty path Python", filePath: "", language: basetypes.LanguagePython, want: ""},
		// 深嵌套
		{name: "deep TS", filePath: "a/b/c/d/e/f/g/test.ts", language: basetypes.LanguageTypeScript, want: "a.b.c.d.e.f.g"},
		// 特殊路径
		{name: "TS with leading slash", filePath: "/root/src/test.ts", language: basetypes.LanguageTypeScript, want: "root.src"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := DerivePackageName(c.filePath, c.language, nil, nil)
			if got != c.want {
				t.Errorf("DerivePackageName(%q, %q) = %q, want %q", c.filePath, c.language, got, c.want)
			}
		})
	}
}

// ==================== FillPkgNames ====================

func TestFillPkgNames(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	fileNode := &basetypes.Node{ID: "test.py", Name: "test.py", Kind: basetypes.KindFile}
	result.AddNode(fileNode)
	funcNode := &basetypes.Node{ID: "fn1", Name: "hello", Kind: basetypes.KindFunction}
	result.AddNode(funcNode)
	classNode := &basetypes.Node{ID: "cls1", Name: "User", Kind: basetypes.KindType, QualName: "custom.User"}
	result.AddNode(classNode)

	em := basetypes.NewNodeEmitter(nil, "test.py", fileNode.ID, "python", result)
	em.PkgName = "app"

	FillPkgNames(&em)

	// 验证空 PkgName 被填充
	if funcNode.PkgName != "app" {
		t.Errorf("funcNode.PkgName = %q, want %q", funcNode.PkgName, "app")
	}
	// 验证空 QualName 被填充
	if funcNode.QualName != "app.hello" {
		t.Errorf("funcNode.QualName = %q, want %q", funcNode.QualName, "app.hello")
	}
	// 验证已有 QualName 不被覆盖
	if classNode.QualName != "custom.User" {
		t.Errorf("classNode.QualName = %q, want %q (should not overwrite)", classNode.QualName, "custom.User")
	}
}

func TestFillPkgNames_EmptyPkg(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	fileNode := &basetypes.Node{ID: "test.py", Name: "test.py", Kind: basetypes.KindFile}
	result.AddNode(fileNode)
	funcNode := &basetypes.Node{ID: "fn1", Name: "hello", Kind: basetypes.KindFunction}
	result.AddNode(funcNode)

	em := basetypes.NewNodeEmitter(nil, "test.py", fileNode.ID, "python", result)
	// PkgName 为空 → FillPkgNames 应跳过
	FillPkgNames(&em)

	if funcNode.PkgName != "" {
		t.Errorf("expected PkgName empty, got %q", funcNode.PkgName)
	}
}
