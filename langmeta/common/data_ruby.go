package common

func init() {
	Register(PackageRule{Language: "ruby", Package: "nokogiri", Mode: MatchPrefix})
}
