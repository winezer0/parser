package langmeta

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestReturnSignatureReceiverAt shares positional, package and projection rules across catalog consumers.
func TestReturnSignatureReceiverAt(t *testing.T) {
	for _, test := range []struct {
		name               string
		signature          ReturnSignature
		slot               int
		awaited, succeeded bool
		wantPkg, wantType  string
	}{
		{"primary package", ReturnSignature{ReturnTypes: []string{"Response"}, ReturnPackage: "other"}, 0, false, false, "other", "Response"},
		{"qualified overrides package", ReturnSignature{ReturnTypes: []string{"*net/http.Response"}, ReturnPackage: "other"}, 0, false, false, "net/http", "Response"},
		{"secondary uses its own package", ReturnSignature{ReturnTypes: []string{"Response", "error"}, ReturnPackage: "other"}, 1, false, false, "declaring", "error"},
		{"secondary qualified", ReturnSignature{ReturnTypes: []string{"int", "*os.File"}}, 1, false, false, "os", "File"},
		{"missing secondary", ReturnSignature{ReturnTypes: []string{"Response"}}, 1, false, false, "", ""},
		{"negative slot", ReturnSignature{ReturnTypes: []string{"Response"}}, -1, false, false, "", ""},
		{"awaited package", ReturnSignature{ReturnTypes: []string{"Task<Response>"}, AwaitedReturnType: "Response", ReturnPackage: "other"}, 0, true, false, "other", "Response"},
		{"unawaited package", ReturnSignature{ReturnTypes: []string{"Task<Response>"}, AwaitedReturnType: "Response", ReturnPackage: "other"}, 0, false, false, "declaring", "Task"},
		{"projection missing", ReturnSignature{ReturnTypes: []string{"Result<Response, Error>"}, ResultProjection: basetypes.ContentProjectionSuccess}, 0, false, false, "", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			pkg, name := test.signature.ReceiverAt(basetypes.LanguageGo, "declaring", test.slot, test.awaited, test.succeeded)
			if pkg != test.wantPkg || name != test.wantType {
				t.Fatalf("ReceiverAt() = (%q, %q), want (%q, %q)", pkg, name, test.wantPkg, test.wantType)
			}
		})
	}
}

// TestReturnTypeAt preserves exact signatures and never substitutes the primary result for another slot.
func TestReturnTypeAt(t *testing.T) {
	for _, test := range []struct {
		name  string
		types []string
		slot  int
		want  string
	}{
		{"primary", []string{" *archive/tar.Reader ", "error"}, 0, "*archive/tar.Reader"},
		{"secondary", []string{"*os.File", "error"}, 1, "error"},
		{"generic", []string{"Task<Response>"}, 0, "Task<Response>"},
		{"negative", []string{"Reader"}, -1, ""},
		{"out of range", []string{"Reader"}, 1, ""},
		{"empty", nil, 0, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := ReturnTypeAt(test.types, test.slot); got != test.want {
				t.Fatalf("ReturnTypeAt() = %q, want %q", got, test.want)
			}
		})
	}
}

// TestProjectedReturnType requires explicit evidence before unwrapping asynchronous or successful results.
func TestProjectedReturnType(t *testing.T) {
	for _, test := range []struct {
		name, raw, awaitedType, projection string
		awaited, succeeded                 bool
		want                               string
	}{
		{"direct", "*os.File", "", "", false, false, "*os.File"},
		{"unawaited", "Task<Response>", "Response", "", false, false, "Task<Response>"},
		{"awaited", "Task<Response>", "Response", "", true, false, "Response"},
		{"await required", "Promise<Response>", "Response", basetypes.ContentProjectionAwaited, false, false, ""},
		{"await proven", "Promise<Response>", "Response", basetypes.ContentProjectionAwaited, true, false, "Response"},
		{"success required", "Result<Response, Error>", "", basetypes.ContentProjectionSuccess, false, false, ""},
		{"success proven", "Result<Response, Error>", "", basetypes.ContentProjectionSuccess, false, true, "Response"},
		{"qualified result", "core::result::Result<bytes::Bytes, Error>", "", basetypes.ContentProjectionSuccess, false, true, "bytes::Bytes"},
		{"nested argument", "Result<Map<Key, Vec<Value>>, Error>", "", basetypes.ContentProjectionSuccess, false, true, "Map<Key, Vec<Value>>"},
		{"single generic argument", "Result<Response>", "", basetypes.ContentProjectionSuccess, false, true, "Response"},
		{"other carrier", "Box<Response>", "", basetypes.ContentProjectionSuccess, false, true, "Box<Response>"},
		{"plain result", "Response", "", basetypes.ContentProjectionSuccess, false, true, "Response"},
		{"malformed generic", "Result<Response", "", basetypes.ContentProjectionSuccess, false, true, "Result<Response"},
		{"unterminated nested argument", "Result<Vec<Response>", "", basetypes.ContentProjectionSuccess, false, true, "Result<Vec<Response>"},
		{"await without success", "Future<Result<Response, Error>>", "Response", basetypes.ContentProjectionAwaitedSuccess, true, false, ""},
		{"success without await", "Future<Result<Response, Error>>", "Response", basetypes.ContentProjectionAwaitedSuccess, false, true, ""},
		{"both proven", "Future<Result<Response, Error>>", "Response", basetypes.ContentProjectionAwaitedSuccess, true, true, "Response"},
		{"awaited result wrapper", "Future<Result<Response, Error>>", "Result<Response, Error>", basetypes.ContentProjectionAwaitedSuccess, true, true, "Response"},
		{"unknown projection", "Response", "", "unknown", true, true, ""},
		{"missing direct signature", "", "Response", "", true, true, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := ProjectedReturnType([]string{test.raw}, test.awaitedType, test.projection, test.awaited, test.succeeded)
			if got != test.want {
				t.Fatalf("ProjectedReturnType() = %q, want %q", got, test.want)
			}
		})
	}
}

// TestReceiverIdentity separates package identity from a full signature without discarding its stored representation.
func TestReceiverIdentity(t *testing.T) {
	for _, test := range []struct{ name, language, pkg, raw, wantPkg, wantType string }{
		{"go pointer", basetypes.LanguageGo, "local", "*archive/tar.Reader", "archive/tar", "Reader"},
		{"go primitive", basetypes.LanguageGo, "bufio", "bool", "bufio", "bool"},
		{"go slice", basetypes.LanguageGo, "net", "[]net.IP", "", ""},
		{"go map", basetypes.LanguageGo, "net", "map[string]net.IP", "", ""},
		{"go channel", basetypes.LanguageGo, "net", "chan net.IP", "", ""},
		{"go function", basetypes.LanguageGo, "net", "func() net.IP", "", ""},
		{"java generic", basetypes.LanguageJava, "java.net.http", "HttpResponse<T>", "java.net.http", "HttpResponse"},
		{"java qualified", basetypes.LanguageJava, "http", "java.util.concurrent.CompletableFuture<Response>", "java.util.concurrent", "CompletableFuture"},
		{"csharp carrier", basetypes.LanguageCSharp, "System.Net.Http", "Task<HttpResponseMessage>", "System.Net.Http", "Task"},
		{"csharp array", basetypes.LanguageCSharp, "System", "Byte[]", "System", "Byte[]"},
		{"rust qualified", basetypes.LanguageRust, "reqwest", "bytes::Bytes", "bytes", "Bytes"},
		{"rust generic", basetypes.LanguageRust, "reqwest", "Result<Response, Error>", "reqwest", "Result"},
		{"cpp scope", basetypes.LanguageCpp, "cpr", "std::future<Response>", "std", "future"},
		{"cpp catalog qualifier", basetypes.LanguageCpp, "cpr", "cpr.Response", "cpr", "Response"},
		{"empty", basetypes.LanguageGo, "local", " ", "", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			pkg, name := ReceiverIdentity(test.language, test.pkg, test.raw)
			if pkg != test.wantPkg || name != test.wantType {
				t.Fatalf("ReceiverIdentity() = (%q, %q), want (%q, %q)", pkg, name, test.wantPkg, test.wantType)
			}
		})
	}
}
