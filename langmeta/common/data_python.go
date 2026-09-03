package common

func init() {
	Register(
		PackageRule{Language: "python", Package: "requests", Mode: MatchPrefix},
		PackageRule{Language: "python", Package: "yaml", Mode: MatchPrefix},
	)
}
