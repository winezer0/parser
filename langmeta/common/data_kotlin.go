package common

func init() {
	Register(PackageRule{Language: "kotlin", Package: "com.fasterxml.jackson", Mode: MatchPrefix})
}
