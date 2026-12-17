package common

import "testing"

func TestIdentifierFieldExternalName(t *testing.T) {
	en := IdentifierFieldExternalName("project_id")

	base := map[string]any{"project_id": "original"}
	en.SetIdentifierArgumentFn(base, "example-project")
	if base["project_id"] != "example-project" {
		t.Fatalf("project_id not set: %v", base)
	}

	got, err := en.GetExternalNameFn(map[string]any{"project_id": "example-project"})
	if err != nil || got != "example-project" {
		t.Fatalf("round trip: got %q, err %v", got, err)
	}
	if len(en.TFPluginFrameworkOptions.ComputedIdentifierAttributes) != 0 {
		t.Fatalf("required identifier must not be marked computed: %v", en.TFPluginFrameworkOptions.ComputedIdentifierAttributes)
	}
}

func TestIdentifierArgumentExternalName(t *testing.T) {
	en := IdentifierArgumentExternalName("policy_id")

	base := map[string]any{"policy_name": "p"}
	en.SetIdentifierArgumentFn(base, "abc")
	if base["policy_id"] != "abc" || base["policy_name"] != "p" {
		t.Fatalf("policy_id not set: %v", base)
	}

	empty := map[string]any{"policy_name": "p"}
	en.SetIdentifierArgumentFn(empty, "")
	if len(empty) != 1 || empty["policy_name"] != "p" {
		t.Fatalf("empty external name must leave base unchanged: %v", empty)
	}

	got, err := en.GetExternalNameFn(base)
	if err != nil || got != "abc" {
		t.Fatalf("round trip: got %q, err %v", got, err)
	}
	for _, st := range []map[string]any{{}, {"policy_id": nil}, {"policy_id": ""}} {
		if _, err := en.GetExternalNameFn(st); err == nil {
			t.Fatalf("expected error for state %v", st)
		}
	}

	if len(en.TFPluginFrameworkOptions.ComputedIdentifierAttributes) != 1 {
		t.Fatal("policy_id must be a computed identifier attribute")
	}
}
