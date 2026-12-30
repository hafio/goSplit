package balance

import (
	"fmt"
	"testing"
)

// TestSummarize covers the whole shape at once: spending totals per person and
// category, settlements kept out of the total but in the balance, currencies
// kept apart, and the ordering the page relies on.
func TestSummarize(t *testing.T) {
	const a, b, c = 1, 2, 3
	got := Summarize([]Entry{
		// A pays 90 for food, split three ways.
		{UserID: a, Currency: "USD", Category: "Food", Expense: true, Paid: 90, Share: 30},
		{UserID: b, Currency: "USD", Category: "Food", Expense: true, Share: 30},
		{UserID: c, Currency: "USD", Category: "Food", Expense: true, Share: 30},
		// B pays 40 for fuel, for B and C.
		{UserID: b, Currency: "USD", Category: "Fuel", Expense: true, Paid: 40, Share: 20},
		{UserID: c, Currency: "USD", Category: "Fuel", Expense: true, Share: 20},
		// C pays A back 30.
		{UserID: c, Currency: "USD", Category: "settlement", Paid: 30},
		{UserID: a, Currency: "USD", Category: "settlement", Share: 30},
		// Another currency never mixes in, and sorts first.
		{UserID: c, Currency: "EUR", Category: "Food", Expense: true, Paid: 7, Share: 7},
	})
	want := []Summary{
		{Currency: "EUR", Total: 7,
			People:     []PersonSpend{{UserID: c, Paid: 7, Share: 7}},
			Categories: []CategorySpend{{"Food", 7}}},
		{Currency: "USD", Total: 130,
			People: []PersonSpend{
				{UserID: a, Paid: 90, Share: 30, Settled: -30},
				{UserID: b, Paid: 40, Share: 50},
				{UserID: c, Paid: 0, Share: 50, Settled: 30},
			},
			Categories: []CategorySpend{{"Food", 90}, {"Fuel", 40}}},
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("Summarize =\n%v\nwant\n%v", got, want)
	}
	for i, bal := range []int64{30, -10, -20} {
		if g := got[1].People[i].Balance(); g != bal {
			t.Errorf("balance of user %d = %d, want %d", got[1].People[i].UserID, g, bal)
		}
	}
	if s := Summarize(nil); len(s) != 0 {
		t.Errorf("Summarize(nil) = %v, want nothing", s)
	}
}

// TestSummarizeCategories: spellings that differ only in case or surrounding
// space are one category under the first spelling, a refund lowers its category
// and the total, and equal amounts order by name.
func TestSummarizeCategories(t *testing.T) {
	got := Summarize([]Entry{
		{UserID: 1, Currency: "USD", Category: "Travel", Expense: true, Paid: 50, Share: 50},
		{UserID: 1, Currency: "USD", Category: "Food", Expense: true, Paid: 30, Share: 30},
		{UserID: 1, Currency: "USD", Category: " food ", Expense: true, Paid: 20, Share: 20},
		{UserID: 1, Currency: "USD", Category: "Gifts", Expense: true, Paid: -10, Share: -10},
	})
	want := []CategorySpend{{"Food", 50}, {"Travel", 50}, {"Gifts", -10}}
	if len(got) != 1 || got[0].Total != 90 || fmt.Sprint(got[0].Categories) != fmt.Sprint(want) {
		t.Fatalf("Summarize = %v, want a total of 90 over %v", got, want)
	}
}

// TestSummarizeOrdersPeople: most paid first, then the larger share, then id.
func TestSummarizeOrdersPeople(t *testing.T) {
	got := Summarize([]Entry{
		{UserID: 4, Currency: "USD", Category: "x", Expense: true, Share: 10},
		{UserID: 3, Currency: "USD", Category: "x", Expense: true, Share: 10},
		{UserID: 2, Currency: "USD", Category: "x", Expense: true, Share: 20},
		{UserID: 1, Currency: "USD", Category: "x", Expense: true, Paid: 40},
	})
	var ids []int64
	for _, p := range got[0].People {
		ids = append(ids, p.UserID)
	}
	if fmt.Sprint(ids) != "[1 2 3 4]" {
		t.Errorf("people order = %v, want [1 2 3 4]", ids)
	}
}

// TestMismatches: agreement is empty whether a settled person is listed as zero
// or left out, and a difference names exactly the people it touches -- including
// someone, or a whole currency, that only one side knows about.
func TestMismatches(t *testing.T) {
	sums := []Summary{{Currency: "USD", People: []PersonSpend{
		{UserID: 1, Paid: 50}, {UserID: 2, Share: 50}, {UserID: 3, Paid: 5, Share: 5},
	}}}
	for _, tc := range []struct {
		name string
		nets map[string]map[int64]int64
		want string
	}{
		{"same", map[string]map[int64]int64{"USD": {1: 50, 2: -50}}, "map[]"},
		{"zero listed", map[string]map[int64]int64{"USD": {1: 50, 2: -50, 3: 0}}, "map[]"},
		{"amounts differ", map[string]map[int64]int64{"USD": {1: 40, 2: -40}}, "map[USD:map[1:true 2:true]]"},
		{"unknown person", map[string]map[int64]int64{"USD": {1: 50, 4: -50}}, "map[USD:map[2:true 4:true]]"},
		{"unknown currency", map[string]map[int64]int64{"USD": {1: 50, 2: -50}, "EUR": {1: 9, 2: -9}}, "map[EUR:map[1:true 2:true]]"},
		{"no debts at all", nil, "map[USD:map[1:true 2:true]]"},
	} {
		if got := fmt.Sprint(Mismatches(sums, tc.nets)); got != tc.want {
			t.Errorf("%s: Mismatches = %s, want %s", tc.name, got, tc.want)
		}
	}
}
