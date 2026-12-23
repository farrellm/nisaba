package handler

import "testing"

func TestResolveLegacyMode(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want legacyMode
	}{
		{"registry passthrough", "story", legacyMode{name: "story"}},
		{"registry passthrough generic", "generic", legacyMode{name: "generic"}},
		// Anansi translations
		{"story-full", "story-full", legacyMode{name: "story"}},
		{"editor-agent", "editor-agent", legacyMode{name: "story-edit"}},
		{"brainstorm-thinking-1", "brainstorm-thinking-1", legacyMode{"brainstorm-tools", "1"}},
		{"brainstorm-thinking-2", "brainstorm-thinking-2", legacyMode{"brainstorm-tools", "2"}},
		// Charlotte translations
		{"story-opus", "story-opus", legacyMode{name: "story"}},
		{"story-start", "story-start", legacyMode{name: "story"}},
		{"story-next", "story-next", legacyMode{name: "story-sequel"}},
		{"continue-opus", "continue-opus", legacyMode{name: "story-sequel"}},
		{"typo continue", "contiunue-opus", legacyMode{name: "story-sequel"}},
		{"rewrite", "rewrite", legacyMode{name: "story-revise"}},
		{"brainstorm", "brainstorm", legacyMode{"brainstorm", "1"}},
		{"brainstorm-c", "brainstorm-c", legacyMode{"brainstorm-creative", "2"}},
		{"revise-outline", "revise-outline", legacyMode{"revise-outline", "1"}},
		{"authors-thinking", "authors-thinking", legacyMode{name: "authors"}},
		// former registry names that carried the climax count
		{"brainstorm-2", "brainstorm-2", legacyMode{"brainstorm", "2"}},
		{"brainstorm-tools-3", "brainstorm-tools-3", legacyMode{"brainstorm-tools", "3"}},
		{"revise-outline-3", "revise-outline-3", legacyMode{"revise-outline", "3"}},
		// no registry/map entry -> generic fallback
		{"image", "image", legacyMode{name: "generic"}},
		{"characters", "characters", legacyMode{name: "generic"}},
		{"unknown", "totally-made-up-mode", legacyMode{name: "generic"}},
		{"empty", "", legacyMode{name: "generic"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := resolveLegacyMode(c.in); got != c.want {
				t.Fatalf("resolveLegacyMode(%q) = %+v, want %+v", c.in, got, c.want)
			}
		})
	}
}
