package common

func init() {
	Register(
		PackageRule{Language: "rust", Package: "serde", Mode: MatchRoot},
		PackageRule{Language: "rust", Package: "serde_json", Mode: MatchRoot},
	)
}
