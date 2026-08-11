package graphrelations

import "testing"

func BenchmarkNormalizeRoutePath(b *testing.B) {
	paths := []string{
		"/users/:id",
		"/workspaces/:wid/tags/:tag",
		"/users/<int:id>",
		"/users/{id}",
		"/users",
		"/api/v1/files/{name}.{ext}",
		"https://api.example.com/v1/users",
		"${API_URL}/users/${id}",
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, p := range paths {
			NormalizeRoutePath(p)
		}
	}
}

func BenchmarkBuildContractID(b *testing.B) {
	for i := 0; i < b.N; i++ {
		BuildContractID("http", "GET", "/api/users/{p1}")
	}
}
