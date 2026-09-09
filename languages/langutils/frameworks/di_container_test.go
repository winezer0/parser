package frameworks

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	"gopkg.in/yaml.v3"
)

func diTestEmitter(filePath string, result *basetypes.ExtractionResult) *tsemitter.NodeEmitter {
	return tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: filePath, FileID: filePath, Language: "", Result: result})
}

func TestDIContainerShortName(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"App\\Foo\\BarImpl", "BarImpl"},
		{"com.app.BarImpl", "BarImpl"},
		{"@App\\Foo\\BarImpl", "BarImpl"},
		{"", ""},
		{"   ", ""},
		{"SimpleName", "SimpleName"},
	}
	for _, tc := range tests {
		got := DIContainerShortName(tc.in)
		if got != tc.want {
			t.Errorf("DIContainerShortName(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestLooksLikeClassFQCN(t *testing.T) {
	if LooksLikeClassFQCN("") {
		t.Error("expected false for empty string")
	}
	if LooksLikeClassFQCN("%parameter%") {
		t.Error("expected false for parameter reference")
	}
	if LooksLikeClassFQCN("!php/const") {
		t.Error("expected false for yaml tag")
	}
	if !LooksLikeClassFQCN("App\\Service\\UserService") {
		t.Error("expected true for valid FQCN")
	}
}

func TestIsSymfonyServicesYAML(t *testing.T) {
	src := []byte(`services:
    App\Service\UserService:
        class: App\Service\UserServiceImpl
`)
	var root yaml.Node
	if err := yaml.Unmarshal(src, &root); err != nil {
		t.Fatal(err)
	}
	mapping := root.Content[0]
	if !IsSymfonyServicesYAML(mapping) {
		t.Error("expected true for Symfony services YAML")
	}
}

func TestIsSymfonyServicesYAML_NonSymfony(t *testing.T) {
	src := []byte(`version: "3"
services:
  web:
    image: nginx
`)
	var root yaml.Node
	if err := yaml.Unmarshal(src, &root); err != nil {
		t.Fatal(err)
	}
	mapping := root.Content[0]
	if IsSymfonyServicesYAML(mapping) {
		t.Error("expected false for docker-compose YAML")
	}
}

func TestExtractSymfonyServicesYAML_Basic(t *testing.T) {
	src := []byte(`services:
    App\SomeInterface:
        class: App\ConcreteImpl
`)
	result := &basetypes.ExtractionResult{}
	node := &basetypes.Node{
		ID: "services.yaml", Kind: basetypes.KindFile,
		Name: "services.yaml", FilePath: "services.yaml",
	}
	result.AddNode(node)
	ExtractSymfonyServicesYAML(src, diTestEmitter("services.yaml", result))

	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeProvides && e.Meta[basetypes.MetaDI] == "symfony" {
			if iface, _ := e.Meta[basetypes.MetaProvidesFor].(string); iface == "SomeInterface" {
				found = true
				if strings.Contains(e.To, "ConcreteImpl") {
					break
				}
			}
		}
	}
	if !found {
		t.Fatal("expected EdgeProvides for SomeInterface -> ConcreteImpl")
	}
}

func TestExtractSymfonyServicesYAML_Alias(t *testing.T) {
	src := []byte(`services:
    App\SomeInterface: '@App\ConcreteImpl'
`)
	result := &basetypes.ExtractionResult{}
	node := &basetypes.Node{
		ID: "services.yaml", Kind: basetypes.KindFile,
		Name: "services.yaml", FilePath: "services.yaml",
	}
	result.AddNode(node)
	ExtractSymfonyServicesYAML(src, diTestEmitter("services.yaml", result))

	var found bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeProvides && e.Meta[basetypes.MetaDI] == "symfony" {
			if iface, _ := e.Meta[basetypes.MetaProvidesFor].(string); iface == "SomeInterface" {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("expected EdgeProvides for alias binding")
	}
}

func TestIsSpringBeansXML(t *testing.T) {
	src := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<beans xmlns="http://www.springframework.org/schema/beans">
    <bean id="userService" class="com.app.UserServiceImpl"/>
</beans>`)
	if !IsSpringBeansXML(src) {
		t.Error("expected true for Spring beans XML")
	}
}

func TestIsSpringBeansXML_NonSpring(t *testing.T) {
	src := []byte(`<?xml version="1.0"?>
<note><to>Tove</to></note>`)
	if IsSpringBeansXML(src) {
		t.Error("expected false for non-Spring XML")
	}
}

func TestParseSpringBeans_Direct(t *testing.T) {
	src := []byte(`<?xml version="1.0"?>
<beans>
    <bean id="com.app.SomeInterface" class="com.app.ConcreteImpl"/>
    <bean id="plainBean" class="com.app.PlainBean"/>
</beans>`)
	beans := ParseSpringBeans(src, "context.xml")
	if len(beans) != 2 {
		t.Fatalf("expected 2 beans, got %d", len(beans))
	}
	if beans[0].id != "com.app.SomeInterface" || beans[0].class != "com.app.ConcreteImpl" {
		t.Fatalf("unexpected first bean: id=%q class=%q", beans[0].id, beans[0].class)
	}
}

func TestParseSpringBeans_RefBased(t *testing.T) {
	src := []byte(`<?xml version="1.0"?>
<beans>
    <bean id="com.app.WorkerInterface" class="com.app.WorkerImpl"/>
    <bean id="consumer" class="com.app.Consumer">
        <constructor-arg ref="com.app.WorkerInterface"/>
        <property name="helper" ref="com.app.WorkerInterface"/>
    </bean>
</beans>`)
	result := &basetypes.ExtractionResult{}
	node := &basetypes.Node{
		ID: "context.xml", Kind: basetypes.KindFile,
		Name: "context.xml", FilePath: "context.xml",
	}
	result.AddNode(node)
	beans := ParseSpringBeans(src, "context.xml")
	EmitSpringBeanBindings(beans, diTestEmitter("context.xml", result))

	var refFound bool
	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeProvides || e.Meta[basetypes.MetaDI] != "spring" {
			continue
		}
		if iface, _ := e.Meta[basetypes.MetaProvidesFor].(string); iface == "WorkerInterface" {
			refFound = true
		}
	}
	if !refFound {
		t.Fatal("expected ref-based EdgeProvides for WorkerInterface")
	}
}

func TestDIContainerProvidesUsesTypeTarget(t *testing.T) {
	src := []byte(`services:
  App\ServiceInterface: App\ServiceImpl
`)
	result := &basetypes.ExtractionResult{}
	result.AddNode(&basetypes.Node{ID: "services.yaml", Kind: basetypes.KindFile, Name: "services.yaml", FilePath: "services.yaml"})
	ExtractSymfonyServicesYAML(src, diTestEmitter("services.yaml", result))
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeProvides || edge.Meta[basetypes.MetaDI] != "symfony" {
			continue
		}
		if target := basetypes.ToNodeFromID(edge.To); target.NodeKind != basetypes.KindType {
			t.Fatalf("DI provider target kind = %q, want %q", target.NodeKind, basetypes.KindType)
		}
		return
	}
	t.Fatal("expected Symfony DI provides edge")
}

func TestDIContainer_NonBoundService(t *testing.T) {
	src := []byte(`services:
    App\ConcreteImpl: ~
`)
	result := &basetypes.ExtractionResult{}
	ExtractSymfonyServicesYAML(src, diTestEmitter("services.yaml", result))

	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeProvides {
			t.Fatalf("expected no EdgeProvides for self-binding, got %v", e)
		}
	}
}
