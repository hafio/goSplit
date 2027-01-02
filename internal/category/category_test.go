package category

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func names(c *Catalog) string {
	out := make([]string, 0, len(c.Items))
	for _, it := range c.Items {
		out = append(out, it.Name)
	}
	return strings.Join(out, ",")
}

// small is a three-entry list, so orders can be written out in full.
func small() *Catalog {
	return &Catalog{Default: "A", Items: []Item{{"A", "🍕"}, {"B", "🛒"}, {"C", "🏠"}}}
}

func TestBuiltin(t *testing.T) {
	c := Builtin()
	if _, ok := c.Find(c.Default); !ok {
		t.Fatalf("default %q is not on the built-in list", c.Default)
	}
	for _, it := range c.Items {
		if got, err := clean(it.Name, it.Emoji); err != nil || got != it {
			t.Errorf("built-in %+v does not pass its own validation: %+v, %v", it, got, err)
		}
	}
}

func TestEmoji(t *testing.T) {
	c := Builtin()
	c.Retired = []Item{{"Pets", "🐶"}}
	for in, want := range map[string]string{
		"Food & drink": "🍕",
		"food & drink": "🍕", // case-insensitive
		"  Coffee ":    "☕", // trims
		"pets":         "🐶", // left the list, still remembered
		"Rent":         "📦", // never known
		"":             "📦",
	} {
		if got := c.Emoji(in); got != want {
			t.Errorf("Emoji(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseEncode(t *testing.T) {
	if c, err := Parse(""); err != nil || names(c) != names(Builtin()) {
		t.Fatalf("Parse(\"\") = %v, %v; want the built-in list", c, err)
	}
	in := small()
	in.Rev, in.Retired = 7, []Item{{"Old", "🐶"}}
	raw, err := in.Encode()
	if err != nil {
		t.Fatal(err)
	}
	out, err := Parse(raw)
	if err != nil || fmt.Sprintf("%+v", out) != fmt.Sprintf("%+v", in) {
		t.Fatalf("round trip = %+v, %v; want %+v", out, err, in)
	}
	for _, bad := range []string{"{", `{"default":"A","items":[]}`, `{"default":"A","items":[{"name":"B"}]}`} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("Parse(%s) accepted a broken list", bad)
		}
	}
}

func TestAdd(t *testing.T) {
	c := small()
	c.Retired = []Item{{"Pets", "🐶"}}
	if err := c.Add("  Pets ", ""); err != nil {
		t.Fatal(err)
	}
	if names(c) != "A,B,C,Pets" || c.Emoji("Pets") != fallbackEmoji || len(c.Retired) != 0 {
		t.Errorf("after Add: %+v, want Pets last with the fallback emoji and no longer retired", c)
	}
	for _, tc := range []struct {
		name, emoji string
		want        error
	}{
		{"", "🍕", ErrName},
		{"two\nlines", "🍕", ErrName},
		{strings.Repeat("x", MaxName+1), "🍕", ErrName},
		{"Settlement", "🍕", ErrReserved},
		{" b ", "🍕", ErrExists},
		{"D", "pizza", ErrEmoji},
		{"D", strings.Repeat("🍕", maxEmoji+1), ErrEmoji},
	} {
		if err := c.Add(tc.name, tc.emoji); !errors.Is(err, tc.want) {
			t.Errorf("Add(%q, %q) = %v, want %v", tc.name, tc.emoji, err, tc.want)
		}
	}
	for i := len(c.Items); i < MaxItems; i++ {
		if err := c.Add(fmt.Sprintf("n%d", i), ""); err != nil {
			t.Fatal(err)
		}
	}
	if err := c.Add("one more", ""); !errors.Is(err, ErrFull) {
		t.Errorf("Add to a full list = %v, want ErrFull", err)
	}
}

func TestUpdate(t *testing.T) {
	for _, tc := range []struct {
		name                          string
		edit                          Edit
		wantNames, wantDef, wantRetir string
	}{
		{"rename, expenses follow", Edit{Name: "b", NewName: "Bee", Emoji: "🐝"}, "A,Bee,C", "A", "[]"},
		{"rename, expenses stay", Edit{Name: "B", NewName: "Bee", KeepOld: true}, "A,Bee,C", "A", "[{B 🛒}]"},
		{"case-only rename retires nothing", Edit{Name: "B", NewName: "b", KeepOld: true}, "A,b,C", "A", "[]"},
		{"renaming the default keeps it the default", Edit{Name: "A", NewName: "Ay"}, "Ay,B,C", "Ay", "[]"},
		{"make default and move first", Edit{Name: "C", NewName: "C", Position: 1, Default: true}, "C,A,B", "C", "[]"},
		{"move past the end is clamped", Edit{Name: "A", NewName: "A", Position: 99}, "B,C,A", "A", "[]"},
	} {
		c := small()
		got, err := c.Update(tc.edit)
		if err != nil || got != tc.edit.NewName {
			t.Errorf("%s: Update = %q, %v", tc.name, got, err)
		}
		if names(c) != tc.wantNames || c.Default != tc.wantDef || fmt.Sprint(c.Retired) != tc.wantRetir {
			t.Errorf("%s: %s default %s retired %v; want %s, %s, %s",
				tc.name, names(c), c.Default, c.Retired, tc.wantNames, tc.wantDef, tc.wantRetir)
		}
	}
	for _, tc := range []struct {
		edit Edit
		want error
	}{
		{Edit{Name: "gone", NewName: "x"}, ErrUnknown},
		{Edit{Name: "B", NewName: " "}, ErrName},
		{Edit{Name: "B", NewName: "c"}, ErrExists},
	} {
		c := small()
		if _, err := c.Update(tc.edit); !errors.Is(err, tc.want) || names(c) != "A,B,C" {
			t.Errorf("Update(%+v) = %v leaving %s, want %v and no change", tc.edit, err, names(c), tc.want)
		}
	}
}

func TestRemove(t *testing.T) {
	c := small()
	if to, err := c.Remove("b", ""); err != nil || to != "" || names(c) != "A,C" || c.Emoji("B") != "🛒" {
		t.Errorf("Remove leaving expenses = %q, %v; list %s, emoji %s", to, err, names(c), c.Emoji("B"))
	}
	c = small()
	if to, err := c.Remove("B", "c"); err != nil || to != "C" || names(c) != "A,C" || len(c.Retired) != 0 {
		t.Errorf("Remove moving expenses = %q, %v; %+v", to, err, c)
	}
	for _, tc := range []struct {
		name, to string
		want     error
	}{{"gone", "", ErrUnknown}, {"a", "", ErrDefault}, {"B", "B", ErrUnknown}, {"B", "gone", ErrUnknown}} {
		if _, err := small().Remove(tc.name, tc.to); !errors.Is(err, tc.want) {
			t.Errorf("Remove(%q, %q) = %v, want %v", tc.name, tc.to, err, tc.want)
		}
	}
}
