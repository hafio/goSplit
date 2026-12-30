package balance

import (
	"sort"
	"strings"
)

// Entry is one person's part of a group's ledger in one currency and category.
// Paid is what they put in and Share is their part of the cost, so an entry
// adds Paid - Share to their balance. Expense is false for rows that only move
// money between people (settlements, conversions, netting): those change
// balances but are not spending.
type Entry struct {
	UserID      int64
	Currency    string
	Category    string
	Expense     bool
	Paid, Share int64
}

// PersonSpend is one person's line in a Summary. Settled is what they paid
// towards settling up minus what they received.
type PersonSpend struct {
	UserID               int64
	Paid, Share, Settled int64
}

// Balance is the person's net position: positive, they are owed.
func (p PersonSpend) Balance() int64 { return p.Paid - p.Share + p.Settled }

// CategorySpend is how much of a Summary's total went to one category.
type CategorySpend struct {
	Category string
	Amount   int64
}

// Summary is a group's spending in one currency. Total counts expenses only.
type Summary struct {
	Currency   string
	Total      int64
	People     []PersonSpend
	Categories []CategorySpend
}

// Summarize totals a group's ledger per currency, per person and per category.
// Categories are free text, so names that differ only in case or surrounding
// space count as one, under the first spelling seen. The order is deterministic:
// currencies by code, people by what they paid, categories by amount, both
// largest first.
func Summarize(entries []Entry) []Summary {
	type totals struct {
		total  int64
		people map[int64]*PersonSpend
		cats   map[string]*CategorySpend
	}
	byCur := map[string]*totals{}
	for _, e := range entries {
		t := byCur[e.Currency]
		if t == nil {
			t = &totals{people: map[int64]*PersonSpend{}, cats: map[string]*CategorySpend{}}
			byCur[e.Currency] = t
		}
		p := t.people[e.UserID]
		if p == nil {
			p = &PersonSpend{UserID: e.UserID}
			t.people[e.UserID] = p
		}
		if !e.Expense {
			p.Settled += e.Paid - e.Share
			continue
		}
		p.Paid += e.Paid
		p.Share += e.Share
		t.total += e.Paid
		name := strings.TrimSpace(e.Category)
		c := t.cats[strings.ToLower(name)]
		if c == nil {
			c = &CategorySpend{Category: name}
			t.cats[strings.ToLower(name)] = c
		}
		c.Amount += e.Paid
	}

	out := make([]Summary, 0, len(byCur))
	for cur, t := range byCur {
		s := Summary{Currency: cur, Total: t.total}
		for _, p := range t.people {
			s.People = append(s.People, *p)
		}
		sort.Slice(s.People, func(i, j int) bool {
			a, b := s.People[i], s.People[j]
			if a.Paid != b.Paid {
				return a.Paid > b.Paid
			}
			if a.Share != b.Share {
				return a.Share > b.Share
			}
			return a.UserID < b.UserID
		})
		for _, c := range t.cats {
			s.Categories = append(s.Categories, *c)
		}
		sort.Slice(s.Categories, func(i, j int) bool {
			a, b := s.Categories[i], s.Categories[j]
			if a.Amount != b.Amount {
				return a.Amount > b.Amount
			}
			return a.Category < b.Category
		})
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Currency < out[j].Currency })
	return out
}

// Mismatches compares every balance in the summaries with nets (per currency,
// per person, positive: is owed) and returns the people who differ, per
// currency. Someone present on one side only counts as zero on the other. An
// empty result means the two agree.
func Mismatches(sums []Summary, nets map[string]map[int64]int64) map[string]map[int64]bool {
	type key struct {
		cur string
		id  int64
	}
	diff := map[key]int64{}
	for _, s := range sums {
		for _, p := range s.People {
			diff[key{s.Currency, p.UserID}] += p.Balance()
		}
	}
	for cur, m := range nets {
		for id, v := range m {
			diff[key{cur, id}] -= v
		}
	}
	out := map[string]map[int64]bool{}
	for k, d := range diff {
		if d == 0 {
			continue
		}
		if out[k.cur] == nil {
			out[k.cur] = map[int64]bool{}
		}
		out[k.cur][k.id] = true
	}
	return out
}
