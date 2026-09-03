package common

func init() {
	Register(PackageRule{Language: "csharp", Package: "Newtonsoft.Json", Mode: MatchPrefix})
}
