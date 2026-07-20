package java

import "testing"

func TestExtractJavaRNModuleNamesPriority(t *testing.T) {
	src := []byte(`package app;

@ReactModule(name = "AnnotatedModule")
public class NativeModule {
    public String getName() {
        return "GetterModule";
    }
}

public class PlainModule {
}
`)
	got := extractJavaRNModuleNames(src)
	if got["NativeModule"] != "AnnotatedModule" {
		t.Fatalf("expected @ReactModule name to win, got %#v", got)
	}
	if got["PlainModule"] != "PlainModule" {
		t.Fatalf("expected class-name fallback for PlainModule, got %#v", got)
	}
}

func TestExtractJavaFabricManagersUsesRNModuleNameAndProps(t *testing.T) {
	src := []byte(`package app;

@ReactModule(name = "FancyView")
public class FancyViewManager {
    @ReactProp(name = "title")
    public void setTitle(View view, String title) {}

    @ReactProp(name = "enabled")
    public void setEnabled(View view, boolean enabled) {}
}
`)
	rnModules := extractJavaRNModuleNames(src)
	managers := extractJavaFabricManagers(src, rnModules)
	if len(managers) != 1 {
		t.Fatalf("expected one Fabric manager, got %#v", managers)
	}
	manager := managers[0]
	if manager.component != "FancyView" {
		t.Fatalf("expected component FancyView, got %q", manager.component)
	}
	if len(manager.props) != 2 || manager.props[0] != "title" || manager.props[1] != "enabled" {
		t.Fatalf("expected props [title enabled], got %#v", manager.props)
	}
}
