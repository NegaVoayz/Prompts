package harness

import "testing"

func TestResolve(t *testing.T) {
	items, err := Resolve("opencode,codex")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].ID != "codex" {
		t.Fatalf("unexpected adapters: %#v", items)
	}
}

func TestResolveUnknown(t *testing.T) {
	if _, err := Resolve("missing"); err == nil {
		t.Fatalf("expected error")
	}
}
