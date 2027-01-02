package web

import (
	"strings"
	"testing"

	"github.com/hafio/gosplit/internal/category"
)

func TestInitials(t *testing.T) {
	cases := []struct {
		name, email, want string
	}{
		{"Priya Sharma", "p@x.com", "PS"},
		{"marcus", "m@x.com", "M"},
		{"  Elena   Kaur  ", "e@x.com", "EK"},
		{"Jean-Luc Picard", "j@x.com", "JP"},
		{"", "alice@example.com", "AL"},
		{"", "42robot@example.com", "42"},
		{"", "", "?"},
		{"   ", "  ", "?"},
		{"李 明", "l@x.com", "李明"},
	}
	for _, c := range cases {
		if got := initials(c.name, c.email); got != c.want {
			t.Errorf("initials(%q,%q)=%q want %q", c.name, c.email, got, c.want)
		}
	}
}

func TestAvatarColorStableAndInRange(t *testing.T) {
	if avatarColor(3) != avatarColor(3) {
		t.Fatal("avatarColor not deterministic")
	}
	// negative ids must not panic and must land in the palette
	seen := map[string]bool{}
	for _, id := range []int64{0, 1, 2, 3, 4, 5, 6, -7, 100} {
		c := avatarColor(id)
		found := false
		for _, p := range avatarPalette {
			if p == c {
				found = true
			}
		}
		if !found {
			t.Errorf("avatarColor(%d)=%q not in palette", id, c)
		}
		seen[c] = true
	}
	if len(seen) < 2 {
		t.Error("expected avatarColor to spread across the palette")
	}
}

// TestViewDataCategories: a view uses the category list it was given, and the
// built-in one when it was given none.
func TestViewDataCategories(t *testing.T) {
	var none ViewData
	if got := none.CategoryList(); len(got) != len(category.Builtin().Items) || none.CategoryEmoji("coffee") != "☕" {
		t.Errorf("without a list: %v, want the built-in one", got)
	}
	own := ViewData{LoadCategories: func() *category.Catalog {
		return &category.Catalog{Default: "Pets", Items: []category.Item{{Name: "Pets", Emoji: "🐶"}}}
	}}
	if got := own.CategoryList(); len(got) != 1 || got[0].Name != "Pets" || own.CategoryEmoji("coffee") != "📦" {
		t.Errorf("with its own list: %v", got)
	}
}

func TestAssetURLFingerprinted(t *testing.T) {
	got := assetURL("app.css")
	if !strings.HasPrefix(got, "/static/app.css?v=") {
		t.Fatalf("assetURL(app.css)=%q want fingerprinted URL", got)
	}
	if assetURL("app.css") != got {
		t.Fatal("assetURL not stable across calls")
	}
	if want := "/static/nope.css"; assetURL("nope.css") != want {
		t.Fatalf("assetURL(nope.css)=%q want %q", assetURL("nope.css"), want)
	}
}
