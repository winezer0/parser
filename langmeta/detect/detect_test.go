package detect

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDetectShebang(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    string
		ok      bool
	}{
		{"direct bash", "#!/bin/bash\necho hi\n", "bash", true},
		{"direct sh", "#!/bin/sh\n", "bash", true},
		{"env python3", "#!/usr/bin/env python3\n", "python", true},
		{"env python", "#!/usr/bin/env python\n", "python", true},
		{"direct perl", "#!/usr/bin/perl -w\n", "perl", true},
		{"env -S flag", "#!/usr/bin/env -S python3 -u\n", "python", true},
		{"env var assignment", "#!/usr/bin/env FOO=bar ruby\n", "ruby", true},
		{"versioned interpreter", "#!/usr/bin/python3.11\n", "python", true},
		{"node", "#!/usr/bin/env node\n", "javascript", true},
		{"no shebang", "echo hi\n", "", false},
		{"empty", "", "", false},
		{"unknown interpreter", "#!/usr/bin/env cobol-run\n", "", false},
		{"hash but no bang", "# a comment\n", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lang, ok := DetectShebang([]byte(tc.content))
			assert.Equal(t, tc.ok, ok)
			assert.Equal(t, tc.want, lang)
		})
	}

	// A UTF-8 BOM ahead of the shebang must not defeat detection.
	bom := append([]byte{0xEF, 0xBB, 0xBF}, []byte("#!/bin/bash\n")...)
	lang, ok := DetectShebang(bom)
	assert.True(t, ok)
	assert.Equal(t, "bash", lang)
}

func TestDetectAmbiguousExt_Header(t *testing.T) {
	// Plain C header — no probe signal
	lang, ok := DetectAmbiguousExt(".h", []byte("int list_len(struct list *l);\n"))
	assert.False(t, ok)
	assert.Empty(t, lang)

	// C++ header — a namespace gives it away
	lang, ok = DetectAmbiguousExt(".h", []byte("namespace ui {\nclass Widget {};\n}\n"))
	assert.True(t, ok)
	assert.Equal(t, "cpp", lang)

	// C++ header detected via :: scope operator
	lang, ok = DetectAmbiguousExt(".h", []byte("inline int f() { return std::max(1, 2); }\n"))
	assert.True(t, ok)
	assert.Equal(t, "cpp", lang)

	// Objective-C header
	lang, ok = DetectAmbiguousExt(".h", []byte("#import <Foundation/Foundation.h>\n@interface View\n@end\n"))
	assert.True(t, ok)
	assert.Equal(t, "objc", lang)
}

func TestDetectAmbiguousExt_DotM(t *testing.T) {
	// Objective-C implementation
	lang, ok := DetectAmbiguousExt(".m", []byte("#import \"View.h\"\n@implementation View\n@end\n"))
	assert.True(t, ok)
	assert.Equal(t, "objc", lang)

	// MATLAB function file
	lang, ok = DetectAmbiguousExt(".m", []byte("function y = solve(x)\n  y = x .^ 2;\nend\n"))
	assert.True(t, ok)
	assert.Equal(t, "matlab", lang)

	// MATLAB class file
	lang, ok = DetectAmbiguousExt(".m", []byte("classdef Point\n  properties\n    x\n  end\nend\n"))
	assert.True(t, ok)
	assert.Equal(t, "matlab", lang)

	// Mathematica package
	lang, ok = DetectAmbiguousExt(".m", []byte("BeginPackage[\"Pkg`\"]\nf[x_] := x^2\nEndPackage[]\n"))
	assert.True(t, ok)
	assert.Equal(t, "mathematica", lang)

	// No probe signal
	lang, ok = DetectAmbiguousExt(".m", []byte("int main() { return 0; }\n"))
	assert.False(t, ok)
	assert.Empty(t, lang)
}

func TestDetectAmbiguousExt_XML(t *testing.T) {
	mapper := []byte(`<?xml version="1.0"?>
<!DOCTYPE mapper PUBLIC "-//mybatis.org//DTD Mapper 3.0//EN" "...">
<mapper namespace="com.app.UserMapper">
  <select id="findUser" resultType="User">SELECT * FROM users WHERE id = #{id}</select>
</mapper>`)
	lang, ok := DetectAmbiguousExt(".xml", mapper)
	assert.True(t, ok)
	assert.Equal(t, "mybatis", lang)

	// Spring beans XML
	beans := []byte(`<?xml version="1.0"?>
<beans xmlns="http://www.springframework.org/schema/beans">
  <bean id="svc" class="com.app.Svc"/>
</beans>`)
	lang, ok = DetectAmbiguousExt(".xml", beans)
	assert.True(t, ok)
	assert.Equal(t, "spring", lang)

	// Generic XML — no specific marker
	lang, ok = DetectAmbiguousExt(".xml", []byte(`<?xml version="1.0"?><config><name>x</name></config>`))
	assert.False(t, ok)
	assert.Empty(t, lang)
}

func TestDetectAmbiguousExt_NilContent(t *testing.T) {
	// Nil content should always return false
	lang, ok := DetectAmbiguousExt(".h", nil)
	assert.False(t, ok)
	assert.Empty(t, lang)

	lang, ok = DetectAmbiguousExt(".m", nil)
	assert.False(t, ok)
	assert.Empty(t, lang)

	lang, ok = DetectAmbiguousExt(".xml", nil)
	assert.False(t, ok)
	assert.Empty(t, lang)
}

func TestDetectFile_ExtensionCoverage(t *testing.T) {
	cases := []struct {
		name string
		path string
		want string
	}{
		{name: "javascript module", path: "src/main.mjs", want: "javascript"},
		{name: "typescript module", path: "src/main.mts", want: "typescript"},
		{name: "python windows", path: "tool.pyw", want: "python"},
		{name: "ruby windows", path: "tool.rbw", want: "ruby"},
		{name: "c source", path: "main.c", want: "c"},
		{name: "c header default", path: "include/api.h", want: "c"},
		{name: "cpp header", path: "include/api.hpp", want: "cpp"},
		{name: "dart", path: "lib/main.dart", want: "dart"},
		{name: "scala script", path: "build.sc", want: "scala"},
		{name: "groovy", path: "Jenkinsfile.groovy", want: "groovy"},
		{name: "swift", path: "App.swift", want: "swift"},
		{name: "zig", path: "main.zig", want: "zig"},
		{name: "objc default", path: "View.m", want: "objc"},
		{name: "generic xml", path: "pom.xml", want: "java"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lang, ok := DetectFile(tc.path, nil)
			assert.True(t, ok)
			assert.Equal(t, tc.want, lang)
		})
	}
}

func TestHasCppMarkers(t *testing.T) {
	cases := []struct {
		content string
		want    bool
	}{
		{"namespace std {}", true},
		{"template<typename T>", true},
		{"template <typename T>", true},
		{"std::cout << x;", true},
		{"public: int x;", true},
		{"private: int y;", true},
		{"protected: void f();", true},
		{"virtual void foo();", true},
		{"return nullptr;", true},
		{"constexpr int x = 1;", true},
		{"int x = 1;", false},
		{"#include <stdio.h>", false},
	}
	for _, tc := range cases {
		t.Run(tc.content[:min(30, len(tc.content))], func(t *testing.T) {
			assert.Equal(t, tc.want, hasCppMarkers([]byte(tc.content)))
		})
	}
}

func TestHasObjCMarkers(t *testing.T) {
	cases := []struct {
		content string
		want    bool
	}{
		{"@interface MyClass", true},
		{"@implementation MyClass", true},
		{"@protocol MyProtocol", true},
		{"@property (nonatomic) int x;", true},
		{"#import <Foundation/Foundation.h>", true},
		{"int main() { return 0; }", false},
		{"#include <stdio.h>", false},
	}
	for _, tc := range cases {
		t.Run(tc.content[:min(30, len(tc.content))], func(t *testing.T) {
			assert.Equal(t, tc.want, hasObjCMarkers([]byte(tc.content)))
		})
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
