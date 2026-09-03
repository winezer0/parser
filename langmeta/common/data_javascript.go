package common

func init() {
	Register(
		PackageRule{Language: "javascript", Package: "axios", Mode: MatchPrefix},
		PackageRule{Language: "javascript", Package: "lodash", Mode: MatchPrefix},
	)
}
