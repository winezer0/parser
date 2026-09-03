package common

func init() {
	Register(
		PackageRule{Language: "java", Package: "com.fasterxml.jackson", Mode: MatchPrefix},
		PackageRule{Language: "java", Package: "com.google.gson", Mode: MatchPrefix},
	)
}
