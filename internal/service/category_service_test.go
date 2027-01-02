package service

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/hafio/gosplit/internal/category"
	"github.com/hafio/gosplit/internal/split"
	"github.com/hafio/gosplit/internal/store"
)

// categoryFixture is a service with one 10.00 expense filed under each name.
func categoryFixture(t *testing.T, names ...string) (*Service, map[string]*store.Expense) {
	t.Helper()
	ctx := context.Background()
	svc, _ := newTestService(t)
	a, b := covUser(t, svc, "A", "a@x.com"), covUser(t, svc, "B", "b@x.com")
	out := map[string]*store.Expense{}
	for _, name := range names {
		e, err := svc.Store.CreateExpense(ctx, &store.Expense{Name: name, Category: name, Amount: 1000,
			SplitType: string(split.EQUAL), ExpenseDate: "2026-01-10", Currency: "USD", PaidBy: a.ID, AddedBy: a.ID},
			[]store.ExpenseParticipant{{UserID: a.ID, Amount: 500}, {UserID: b.ID, Amount: -500}})
		if err != nil {
			t.Fatal(err)
		}
		out[name] = e
	}
	return svc, out
}

// wantCategory asserts the category an expense is stored under.
func wantCategory(t *testing.T, svc *Service, e *store.Expense, want string) {
	t.Helper()
	got, err := svc.Store.GetExpense(context.Background(), e.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Category != want {
		t.Errorf("%s is filed under %q, want %q", e.Name, got.Category, want)
	}
}

func TestPickCategory(t *testing.T) {
	ctx := context.Background()
	svc, _ := newTestService(t)
	for _, tc := range []struct {
		submitted, current, want string
		err                      error
	}{
		{"Coffee", "", "Coffee", nil},
		{" coffee ", "", "Coffee", nil}, // the list's spelling
		{"", "", "general", nil},        // the default
		{"Pets", "", "", ErrCategory},
		{"settlement", "", "", ErrCategory},
		{"Pets", "Pets", "Pets", nil}, // an edit keeps a category that left the list
		{"", "Pets", "Pets", nil},
		{"Coffee", "Pets", "Coffee", nil},
		{"Nope", "Pets", "", ErrCategory},
	} {
		got, err := svc.pickCategory(ctx, tc.submitted, tc.current)
		if got != tc.want || !errors.Is(err, tc.err) {
			t.Errorf("pickCategory(%q, %q) = %q, %v; want %q, %v", tc.submitted, tc.current, got, err, tc.want, tc.err)
		}
	}
}

// TestRenameCategoryChoice: the admin decides whether existing expenses follow a
// rename. Left alone, they keep the old name and its emoji, the name can no
// longer be picked, and a recurring one goes on producing it -- it copies its
// original. Renamed along, the recurrence follows too, for the same reason.
func TestRenameCategoryChoice(t *testing.T) {
	ctx := context.Background()
	for _, keep := range []bool{true, false} {
		svc, es := categoryFixture(t, "Coffee", "Travel")
		if _, err := svc.Store.CreateRecurrence(ctx, &store.ExpenseRecurrence{
			CronExpression: "0 0 * * *", JobName: "job", TemplateExpenseID: es["Coffee"].ID, CreatedBy: es["Coffee"].AddedBy,
			NextRunAt: sql.NullString{String: "2020-01-01T00:00:00.000Z", Valid: true},
		}); err != nil {
			t.Fatal(err)
		}
		if err := svc.UpdateCategory(ctx, 1, 0, category.Edit{Name: "Coffee", NewName: "Cafe", Emoji: "🥐", KeepOld: keep}); err != nil {
			t.Fatal(err)
		}
		want := "Cafe"
		if keep {
			want = "Coffee"
			if got := svc.Categories(ctx).Emoji("Coffee"); got != "☕" {
				t.Errorf("the old name lost its emoji: %s", got)
			}
		}
		if _, err := svc.pickCategory(ctx, "Coffee", ""); !errors.Is(err, ErrCategory) {
			t.Errorf("keep %v: the old name can still be picked (%v)", keep, err)
		}
		wantCategory(t, svc, es["Coffee"], want)
		wantCategory(t, svc, es["Travel"], "Travel")
		if n, err := svc.GenerateDueRecurrences(ctx); err != nil || n != 1 {
			t.Fatalf("recurrence generated %d (%v), want 1", n, err)
		}
		var copied string
		if err := svc.Store.DB.QueryRow(`SELECT category FROM expenses WHERE recurrence_id IS NOT NULL`).Scan(&copied); err != nil {
			t.Fatal(err)
		}
		if copied != want {
			t.Errorf("keep %v: the recurring copy is filed under %q, want %q", keep, copied, want)
		}
	}
}

// TestRemoveCategory: removing leaves the expenses alone unless a category to
// move them to is named, and the default has to be replaced before it can go.
func TestRemoveCategory(t *testing.T) {
	ctx := context.Background()
	svc, es := categoryFixture(t, "Coffee", "Travel", "general")
	if err := svc.RemoveCategory(ctx, 1, 0, "Coffee", ""); err != nil {
		t.Fatal(err)
	}
	if err := svc.RemoveCategory(ctx, 1, 1, "Travel", "Transport"); err != nil {
		t.Fatal(err)
	}
	if err := svc.RemoveCategory(ctx, 1, 2, "general", "Other"); !errors.Is(err, category.ErrDefault) {
		t.Errorf("removing the default = %v, want ErrDefault", err)
	}
	wantCategory(t, svc, es["Coffee"], "Coffee")
	wantCategory(t, svc, es["Travel"], "Transport")
	wantCategory(t, svc, es["general"], "general")
	cats := svc.Categories(ctx)
	for _, name := range []string{"Coffee", "Travel"} {
		if _, ok := cats.Find(name); ok {
			t.Errorf("%s is still on the list", name)
		}
	}
}

// TestCategoryListGuards: a change made from an outdated list is refused, and an
// unreadable stored list still lets people pick from the built-in one but is
// never overwritten by a change.
func TestCategoryListGuards(t *testing.T) {
	ctx := context.Background()
	svc, _ := newTestService(t)
	if err := svc.AddCategory(ctx, 1, 0, "Pets", "🐶"); err != nil {
		t.Fatal(err)
	}
	if err := svc.AddCategory(ctx, 1, 0, "Toys", "🧸"); !errors.Is(err, ErrCategoriesChanged) {
		t.Errorf("change from an outdated list = %v, want ErrCategoriesChanged", err)
	}
	cats := svc.Categories(ctx)
	if _, ok := cats.Find("Toys"); ok || cats.Rev != 1 || cats.Emoji("Pets") != "🐶" {
		t.Errorf("list after one good and one refused change: %+v", cats)
	}

	broken, _ := newTestService(t)
	if _, err := broken.Store.SaveCategoryList(ctx, "", "{", nil); err != nil {
		t.Fatal(err)
	}
	if got := broken.Categories(ctx).Default; got != category.Builtin().Default {
		t.Errorf("default with an unreadable list = %q, want the built-in one", got)
	}
	if err := broken.AddCategory(ctx, 1, 0, "Pets", ""); err == nil {
		t.Error("a change was saved over an unreadable list")
	}
	if raw, err := broken.Store.GetCategoryList(ctx); err != nil || raw != "{" {
		t.Errorf("stored list = %q (%v), want it untouched", raw, err)
	}

	_ = broken.Store.Close()
	if err := broken.AddCategory(ctx, 1, 0, "Pets", ""); err == nil {
		t.Error("a change succeeded without a database")
	}
}
