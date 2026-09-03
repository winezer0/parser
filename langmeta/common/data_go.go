package common

func init() {
	Register(
		PackageRule{Language: "go", Package: "github.com/gin-gonic/gin", Mode: MatchPrefix},
		PackageRule{Language: "go", Package: "github.com/gorilla/mux", Mode: MatchPrefix},
		PackageRule{Language: "go", Package: "github.com/go-redis/redis", Mode: MatchPrefix},
		PackageRule{Language: "go", Package: "gorm.io/gorm", Mode: MatchPrefix},
		PackageRule{Language: "go", Package: "gopkg.in/yaml.v3", Mode: MatchPrefix},
	)
}
