package service

import (
	"context"
	"errors"
	"log/slog"

	"github.com/hafio/gosplit/internal/category"
	"github.com/hafio/gosplit/internal/store"
)

var (
	// ErrCategory refuses a submitted category the list does not offer.
	ErrCategory = errors.New("choose a category from the list")
	// ErrCategoriesChanged refuses a change made from an outdated list.
	ErrCategoriesChanged = errors.New("someone else changed the categories in the meantime; review the list below and try again")
)

// loadCategories reads the category list along with the raw value it came from,
// which a save must present again.
func (s *Service) loadCategories(ctx context.Context) (*category.Catalog, string, error) {
	raw, err := s.Store.GetCategoryList(ctx)
	if err != nil {
		return nil, "", err
	}
	c, err := category.Parse(raw)
	return c, raw, err
}

// Categories returns the category list. An unreadable one is logged and answered
// with the built-in list: it only decides what can be picked, so it must not
// take the expense pages down with it.
func (s *Service) Categories(ctx context.Context) *category.Catalog {
	c, _, err := s.loadCategories(ctx)
	if err != nil {
		slog.Warn("category list unreadable, offering the built-in one", "err", err)
		return category.Builtin()
	}
	return c
}

// pickCategory checks a submitted category against the list and returns it in
// the list's spelling. current is the category the expense already has, or ""
// for a new one: it is always accepted, so correcting an amount never forces
// someone to re-file an expense whose category has left the list.
func (s *Service) pickCategory(ctx context.Context, submitted, current string) (string, error) {
	blank := category.Key(submitted) == ""
	if current != "" && (blank || category.Key(submitted) == category.Key(current)) {
		return current, nil
	}
	cats := s.Categories(ctx)
	if blank {
		return cats.Default, nil
	}
	it, ok := cats.Find(submitted)
	if !ok {
		return "", ErrCategory
	}
	return it.Name, nil
}

// AddCategory puts a new category at the end of the list. rev is the revision of
// the list the admin was looking at, here and below.
func (s *Service) AddCategory(ctx context.Context, actorID, rev int64, name, emoji string) error {
	return s.changeCategories(ctx, actorID, rev, func(c *category.Catalog) (*store.Relabel, error) {
		return nil, c.Add(name, emoji)
	})
}

// UpdateCategory edits one category. Unless e.KeepOld is set, expenses already
// filed under it -- collapsed and deleted ones included -- follow a new name.
func (s *Service) UpdateCategory(ctx context.Context, actorID, rev int64, e category.Edit) error {
	return s.changeCategories(ctx, actorID, rev, func(c *category.Catalog) (*store.Relabel, error) {
		old, _ := c.Find(e.Name)
		name, err := c.Update(e)
		if err != nil || e.KeepOld || name == old.Name {
			return nil, err
		}
		return relabel(old.Name, name), nil
	})
}

// RemoveCategory takes a category off the list. Its expenses move to moveTo, or
// keep the old name when that is "".
func (s *Service) RemoveCategory(ctx context.Context, actorID, rev int64, name, moveTo string) error {
	return s.changeCategories(ctx, actorID, rev, func(c *category.Catalog) (*store.Relabel, error) {
		to, err := c.Remove(name, moveTo)
		if err != nil || to == "" {
			return nil, err
		}
		return relabel(name, to), nil
	})
}

func relabel(from, to string) *store.Relabel {
	key := category.Key(from)
	return &store.Relabel{From: func(name string) bool { return category.Key(name) == key }, To: to}
}

// changeCategories applies change to the current list and saves it together with
// the relabel it asks for. Unlike Categories it does not fall back to the
// built-in list: saving over an unreadable one would lose it.
func (s *Service) changeCategories(ctx context.Context, actorID, rev int64,
	change func(*category.Catalog) (*store.Relabel, error)) error {
	c, raw, err := s.loadCategories(ctx)
	if err != nil {
		return err
	}
	if c.Rev != rev {
		return ErrCategoriesChanged
	}
	rl, err := change(c)
	if err != nil {
		return err
	}
	c.Rev++
	value, err := c.Encode()
	if err != nil { // cov:ignore impossible: marshals plain strings and integers
		return err
	}
	n, err := s.Store.SaveCategoryList(ctx, raw, value, rl)
	if errors.Is(err, store.ErrStaleCategoryList) { // cov:ignore race: a save landed since the read above; the store half is tested there
		return ErrCategoriesChanged
	}
	if err != nil { // cov:ignore store-fault: needs a failing database
		return err
	}
	slog.Info("category list changed", "admin", actorID, "rev", c.Rev, "expenses_relabelled", n)
	return nil
}
