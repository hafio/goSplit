// Package category holds the instance's list of expense categories: what the
// picker offers, in which order, with which emoji, and which one a new expense
// starts on. Admins manage it.
//
// The list governs input only. An expense stores its category as plain text, and
// everything that counts or totals categories reads those stored names, never
// this list -- so an expense whose category has left the list still counts under
// the name it carries.
package category

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// MaxName bounds a name so it fits the picker's tiles.
	MaxName = 30
	// MaxItems bounds the list so the picker stays usable.
	MaxItems = 50
	// maxEmoji is in code points: a family or flag emoji is one glyph on screen
	// but up to ten of them.
	maxEmoji = 12
	// fallbackEmoji is shown for a name the list has never known.
	fallbackEmoji = "📦"
)

// Errors an admin can cause; each says what to do about it.
var (
	ErrName     = fmt.Errorf("a category name must be 1 to %d characters, without line breaks", MaxName)
	ErrReserved = errors.New("the app uses that name for its own entries (settlement, conversion, netting, archive); choose another")
	ErrExists   = errors.New("that category is already on the list; to merge two, remove one and move its expenses to the other")
	ErrEmoji    = errors.New("enter a single emoji, or leave it empty")
	ErrUnknown  = errors.New("that category is not on the list; reload the page and try again")
	ErrDefault  = errors.New("the default category cannot be removed; make another one the default first")
	ErrFull     = fmt.Errorf("the list is full (%d categories); remove one first", MaxItems)
)

// reserved are the names the app writes on its own entries.
var reserved = []string{"settlement", "conversion", "netting", "archive"}

// Item is one category with its display emoji.
type Item struct {
	Name  string `json:"name"`
	Emoji string `json:"emoji"`
}

// Catalog is the whole list. Rev counts saved changes, so a form rendered from
// an older list can be told apart from a current one.
type Catalog struct {
	Rev     int64  `json:"rev"`
	Default string `json:"default"`
	Items   []Item `json:"items"`
	// Retired keeps the emoji of names that left the list while expenses still
	// carry them. They are never offered for input.
	Retired []Item `json:"retired,omitempty"`
}

// Builtin returns the list an instance starts with.
func Builtin() *Catalog {
	return &Catalog{Default: "general", Items: []Item{
		{"general", fallbackEmoji},
		{"Food & drink", "🍕"},
		{"Groceries", "🛒"},
		{"Home", "🏠"},
		{"Transport", "🚕"},
		{"Entertainment", "🎬"},
		{"Utilities", "💡"},
		{"Travel", "✈️"},
		{"Health", "🏥"},
		{"Gifts", "🎁"},
		{"Coffee", "☕"},
		{"Fuel", "⛽"},
		{"Other", fallbackEmoji},
	}}
}

// Parse reads a stored list; "" means none was ever saved, which is Builtin.
func Parse(raw string) (*Catalog, error) {
	if raw == "" {
		return Builtin(), nil
	}
	c := &Catalog{}
	if err := json.Unmarshal([]byte(raw), c); err != nil {
		return nil, fmt.Errorf("category: stored list is not valid JSON: %w", err)
	}
	if c.index(c.Default) < 0 {
		return nil, fmt.Errorf("category: stored list has no entry for its default %q", c.Default)
	}
	return c, nil
}

// Encode renders the list for storage.
func (c *Catalog) Encode() (string, error) {
	b, err := json.Marshal(c)
	return string(b), err
}

// Key folds a name for comparison: names that differ only in case or
// surrounding space are one category.
func Key(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

func indexOf(items []Item, name string) int {
	return slices.IndexFunc(items, func(i Item) bool { return Key(i.Name) == Key(name) })
}

func (c *Catalog) index(name string) int { return indexOf(c.Items, name) }

// Find returns the listed category matching name.
func (c *Catalog) Find(name string) (Item, bool) {
	if i := c.index(name); i >= 0 {
		return c.Items[i], true
	}
	return Item{}, false
}

// IsDefault reports whether name is the category a new expense starts on.
func (c *Catalog) IsDefault(name string) bool { return Key(name) == Key(c.Default) }

// Emoji returns the emoji for a stored name: the list's, else the one it had
// when it left the list, else a generic box.
func (c *Catalog) Emoji(name string) string {
	if it, ok := c.Find(name); ok {
		return it.Emoji
	}
	if i := indexOf(c.Retired, name); i >= 0 {
		return c.Retired[i].Emoji
	}
	return fallbackEmoji
}

// clean validates and normalizes an entry typed by an admin.
func clean(name, emoji string) (Item, error) {
	name, emoji = strings.TrimSpace(name), strings.TrimSpace(emoji)
	if n := utf8.RuneCountInString(name); n == 0 || n > MaxName || strings.ContainsFunc(name, unicode.IsControl) {
		return Item{}, ErrName
	}
	if slices.Contains(reserved, Key(name)) {
		return Item{}, ErrReserved
	}
	if emoji == "" {
		emoji = fallbackEmoji
	}
	if utf8.RuneCountInString(emoji) > maxEmoji || strings.ContainsFunc(emoji, notEmoji) {
		return Item{}, ErrEmoji
	}
	return Item{Name: name, Emoji: emoji}, nil
}

// notEmoji rejects what an emoji never contains. It is a sanity check, not a
// definition: the set of emoji grows every year.
func notEmoji(r rune) bool { return unicode.IsLetter(r) || unicode.IsControl(r) || unicode.IsSpace(r) }

// unretire forgets a retired name that is on the list again.
func (c *Catalog) unretire(name string) {
	c.Retired = slices.DeleteFunc(c.Retired, func(i Item) bool { return Key(i.Name) == Key(name) })
}

func (c *Catalog) retire(it Item) {
	c.unretire(it.Name)
	c.Retired = append(c.Retired, it)
}

// Add appends a category.
func (c *Catalog) Add(name, emoji string) error {
	it, err := clean(name, emoji)
	if err != nil {
		return err
	}
	if c.index(it.Name) >= 0 {
		return ErrExists
	}
	if len(c.Items) >= MaxItems {
		return ErrFull
	}
	c.Items = append(c.Items, it)
	c.unretire(it.Name)
	return nil
}

// Edit is a change to one listed category.
type Edit struct {
	Name     string // the entry to change
	NewName  string
	Emoji    string
	Position int  // 1-based, clamped to the list; 0 keeps the place
	Default  bool // make it the default; false leaves the default alone
	// KeepOld says existing expenses stay under the old name when it changes, so
	// its emoji has to be remembered.
	KeepOld bool
}

// Update applies e and returns the category's name afterwards.
func (c *Catalog) Update(e Edit) (string, error) {
	i := c.index(e.Name)
	if i < 0 {
		return "", ErrUnknown
	}
	it, err := clean(e.NewName, e.Emoji)
	if err != nil {
		return "", err
	}
	if j := c.index(it.Name); j >= 0 && j != i {
		return "", ErrExists
	}
	old := c.Items[i]
	if e.Default || c.IsDefault(old.Name) {
		c.Default = it.Name
	}
	c.Items[i] = it
	c.unretire(it.Name)
	if e.KeepOld && Key(old.Name) != Key(it.Name) {
		c.retire(old)
	}
	if e.Position > 0 {
		at := min(e.Position, len(c.Items)) - 1
		c.Items = slices.Insert(slices.Delete(c.Items, i, i+1), at, it)
	}
	return it.Name, nil
}

// Remove takes a category off the list. moveTo names the listed category its
// expenses go to, or is "" when they keep the old name; Remove returns it in the
// list's own spelling.
func (c *Catalog) Remove(name, moveTo string) (string, error) {
	i := c.index(name)
	if i < 0 {
		return "", ErrUnknown
	}
	if c.IsDefault(name) {
		return "", ErrDefault
	}
	old := c.Items[i]
	c.Items = slices.Delete(c.Items, i, i+1)
	if moveTo == "" {
		c.retire(old)
		return "", nil
	}
	target, ok := c.Find(moveTo)
	if !ok {
		return "", ErrUnknown
	}
	return target.Name, nil
}
