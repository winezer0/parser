package pipeline_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/csharp"
	"github.com/winezer0/parser/languages/kotlin"
	"github.com/winezer0/parser/languages/php"
	"github.com/winezer0/parser/languages/rust"
	parserpipeline "github.com/winezer0/parser/pipeline"
)

// TestRouteRegistrationDoesNotEmitCalls protects the separation between route
// registration facts and ordinary business calls.
func TestRouteRegistrationDoesNotEmitCalls(t *testing.T) {
	cases := []struct {
		name    string
		file    string
		source  []byte
		newPipe func() *parserpipeline.ExtractPipeline
	}{
		{
			name:    "aspnet",
			file:    "Routes.cs",
			source:  []byte("using Microsoft.AspNetCore.Mvc;\nclass UsersController { [HttpGet(\"/users\")] public string List() { return \"ok\"; } }\n"),
			newPipe: func() *parserpipeline.ExtractPipeline { return csharp.NewCSharpExtractor() },
		},
		{
			name:    "laravel",
			file:    "web.php",
			source:  []byte("<?php\nRoute::get('/users', 'UserController@index');\n"),
			newPipe: func() *parserpipeline.ExtractPipeline { return php.NewPHPExtractor() },
		},
		{
			name:    "thinkphp",
			file:    "route.php",
			source:  []byte("<?php\n\\think\\facade\\Route::get('users', 'UserController@index');\n"),
			newPipe: func() *parserpipeline.ExtractPipeline { return php.NewPHPExtractor() },
		},
		{
			name:    "spring-mvc",
			file:    "Users.kt",
			source:  []byte("@RestController\nclass Users { @GetMapping(\"/users\") fun list(): String = \"ok\" }\n"),
			newPipe: func() *parserpipeline.ExtractPipeline { return kotlin.NewKotlinExtractor() },
		},
		{
			name:    "ktor",
			file:    "Application.kt",
			source:  []byte("import io.ktor.server.routing.*\nfun Application.module() { get(\"/users\") {} }\n"),
			newPipe: func() *parserpipeline.ExtractPipeline { return kotlin.NewKotlinExtractor() },
		},
		{
			name:    "axum",
			file:    "main.rs",
			source:  []byte("use axum::Router;\nasync fn handler() -> &'static str { \"ok\" }\nfn main() { Router::new().route(\"/users\", axum::routing::get(handler)); }\n"),
			newPipe: func() *parserpipeline.ExtractPipeline { return rust.NewRustExtractor() },
		},
		{
			name:    "actix",
			file:    "main.rs",
			source:  []byte("use actix_web::get;\n#[get(\"/users\")]\nasync fn users() -> &'static str { \"ok\" }\n"),
			newPipe: func() *parserpipeline.ExtractPipeline { return rust.NewRustExtractor() },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := tc.newPipe().Extract(tc.file, tc.source, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, edge := range result.Edges {
				if edge != nil && edge.Kind == basetypes.EdgeCalls {
					t.Fatalf("route registration emitted EdgeCalls: %#v", edge)
				}
			}
		})
	}
}
