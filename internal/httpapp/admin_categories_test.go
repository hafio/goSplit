package httpapp

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// wantPage asserts the status and what the page does and does not contain.
func wantPage(t *testing.T, what string, resp *http.Response, status int, has, hasNot []string) {
	t.Helper()
	page := body(t, resp)
	if resp.StatusCode != status {
		t.Errorf("%s = %d, want %d", what, resp.StatusCode, status)
	}
	for _, s := range has {
		if !strings.Contains(page, s) {
			t.Errorf("%s: page missing %q", what, s)
		}
	}
	for _, s := range hasNot {
		if strings.Contains(page, s) {
			t.Errorf("%s: page unexpectedly contains %q", what, s)
		}
	}
}

// pickerOption is the category picker's radio for name on the expense form.
func pickerOption(name string) string { return `name="category" value="` + name + `"` }

// TestAdminCategoriesRequiresAdmin: only an admin reaches the page or any of its
// actions, and a refused action changes nothing.
func TestAdminCategoriesRequiresAdmin(t *testing.T) {
	h := tripHarness(t) // signed in as Alice, a plain user
	covNoRedirect(h)
	resps := map[string]*http.Response{
		"GET":    h.get("/admin/categories"),
		"create": h.post("/admin/categories/create", url.Values{"rev": {"0"}, "new_name": {"Pets"}}),
		"update": h.post("/admin/categories/update", url.Values{"rev": {"0"}, "name": {"Coffee"}, "new_name": {"Cafe"}}),
		"remove": h.post("/admin/categories/remove", url.Values{"rev": {"0"}, "name": {"Coffee"}}),
	}
	for what, resp := range resps {
		wantPage(t, what, resp, http.StatusForbidden, nil, nil)
	}
	if n := countOf(t, h, `SELECT COUNT(*) FROM app_metadata`); n != 0 {
		t.Errorf("%d category lists saved by a non-admin", n)
	}
}

// TestAdminManagesCategories walks the page: what an admin adds, renames, makes
// the default or removes is what the expense form offers next, while the group
// summary keeps following the names stored on the expenses.
func TestAdminManagesCategories(t *testing.T) {
	h := adminOutsiderHarness(t) // the 100.00 Hotel is filed under "general"
	ok := http.StatusOK

	wantPage(t, "the built-in list", h.get("/admin/categories"), ok,
		[]string{"Food &amp; drink", "Expenses: 1", `name="rev" value="0"`}, nil)
	wantPage(t, "admin console", h.get("/admin"), ok, []string{`href="/admin/categories"`}, nil)

	wantPage(t, "add", h.post("/admin/categories/create", url.Values{
		"rev": {"0"}, "new_name": {"Pets"}, "emoji": {"🐶"}}), ok, []string{"Categories updated", "Pets", "🐶"}, nil)
	wantPage(t, "expense form after the add", h.get("/expenses/new"), ok,
		[]string{pickerOption("Pets"), pickerOption("general") + " checked"}, nil)

	// Rename without touching expenses: the summary still says "general".
	wantPage(t, "rename, expenses stay", h.post("/admin/categories/update", url.Values{
		"rev": {"1"}, "name": {"general"}, "new_name": {"Everyday"}, "emoji": {"🧺"}, "position": {"1"}}), ok,
		[]string{"Categories updated", "Everyday"}, nil)
	wantPage(t, "expense form after the rename", h.get("/expenses/new"), ok,
		[]string{pickerOption("Everyday") + " checked"}, []string{pickerOption("general")})
	wantPage(t, "summary after the rename", h.get("/groups/1"), ok,
		[]string{`<div class="l-title">general</div>`}, []string{"Everyday"})

	// Put it back and rename it along with its expenses; also move the default.
	wantPage(t, "add back", h.post("/admin/categories/create", url.Values{"rev": {"2"}, "new_name": {"general"}}), ok,
		[]string{"Expenses: 1"}, nil)
	wantPage(t, "rename, expenses follow", h.post("/admin/categories/update", url.Values{
		"rev": {"3"}, "name": {"general"}, "new_name": {"Lodging"}, "emoji": {"🛏️"}, "position": {"1"},
		"default": {"1"}, "rename_existing": {"1"}}), ok, []string{"Categories updated"}, nil)
	wantPage(t, "summary after the full rename", h.get("/groups/1"), ok,
		[]string{`<div class="l-title">Lodging</div>`, "🛏️"}, []string{`<div class="l-title">general</div>`})
	wantPage(t, "expense form after the new default", h.get("/expenses/new"), ok,
		[]string{pickerOption("Lodging") + " checked"}, nil)

	// Removing the default is refused; another one goes, and its expenses move.
	wantPage(t, "remove the default", h.post("/admin/categories/remove", url.Values{"rev": {"4"}, "name": {"Lodging"}}),
		http.StatusBadRequest, []string{"Could not change the categories: the default category cannot be removed"}, nil)
	wantPage(t, "new default", h.post("/admin/categories/update", url.Values{
		"rev": {"4"}, "name": {"Travel"}, "new_name": {"Travel"}, "emoji": {"🧳"}, "default": {"1"}}), ok, nil, nil)
	wantPage(t, "remove and move", h.post("/admin/categories/remove", url.Values{
		"rev": {"5"}, "name": {"Lodging"}, "move_to": {"Travel"}}), ok, []string{"Categories updated"}, []string{"Lodging"})
	if e := expenseByName(t, h, "Hotel"); e.Category != "Travel" {
		t.Errorf("Hotel is filed under %q after the move, want Travel", e.Category)
	}

	// A form from an outdated page, or without a revision, changes nothing.
	for _, rev := range []string{"5", ""} {
		wantPage(t, "outdated form", h.post("/admin/categories/create", url.Values{"rev": {rev}, "new_name": {"Late"}}),
			http.StatusConflict, []string{"someone else changed the categories"}, []string{"<div class=\"l-title\">Late"})
	}
}

// TestExpenseCategoryMustBeListed: the server holds an expense to the list, not
// just the picker, and hands the form back ready to save; an edit may keep a
// category that has since left the list.
func TestExpenseCategoryMustBeListed(t *testing.T) {
	h := tripHarness(t)
	form := func(category string) url.Values {
		return url.Values{"name": {"Taxi"}, "amount": {"10.00"}, "currency": {"USD"}, "category": {category},
			"date": {"2026-03-11"}, "method": {"EQUAL"}, "paid_by": {"1"},
			"group_id": {"1"}, "include_1": {"1"}, "include_2": {"1"}}
	}
	refused := []string{`<p class="field-err">choose a category from the list</p>`, `value="Taxi"`}
	wantPage(t, "add with an unlisted category", h.post("/expenses", form("Nope")), http.StatusBadRequest,
		append(refused, pickerOption("general")+" checked"), []string{pickerOption("Nope")})
	if n := countOf(t, h, `SELECT COUNT(*) FROM expenses WHERE name = 'Taxi'`); n != 0 {
		t.Fatal("an expense was saved under an unlisted category")
	}
	// Refused for another reason, the form keeps the category that was picked.
	bad := form("coffee")
	bad.Set("amount", "ten")
	wantPage(t, "add with a bad amount", h.post("/expenses", bad), http.StatusBadRequest,
		[]string{"invalid amount", pickerOption("Coffee") + " checked"}, nil)

	_ = body(t, h.post("/expenses", form("coffee")))
	e := expenseByName(t, h, "Taxi")
	if e.Category != "Coffee" {
		t.Errorf("stored category = %q, want the list's spelling", e.Category)
	}
	if _, err := h.st.DB.Exec(`UPDATE expenses SET category = 'Cab' WHERE name = 'Taxi'`); err != nil {
		t.Fatal(err)
	}
	edit := func(category string) *http.Response {
		f := form(category)
		f.Del("group_id")
		f.Set("target_group", "1")
		f.Set("version", "1")
		return h.post("/expenses/"+e.ID+"/move", f)
	}
	wantPage(t, "edit to an unlisted category", edit("Nope"), http.StatusBadRequest,
		append(refused, pickerOption("Cab")+" checked"), []string{pickerOption("Nope")})
	wantPage(t, "edit keeping its category", edit("Cab"), http.StatusOK, []string{"Cab"}, nil)
	if got := expenseByName(t, h, "Taxi"); got.Category != "Cab" || got.Version != 2 {
		t.Errorf("after the edit: category %q version %d, want Cab and 2", got.Category, got.Version)
	}
}
