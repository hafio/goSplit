package httpapp

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/hafio/gosplit/internal/category"
	"github.com/hafio/gosplit/internal/service"
)

// categoryRow is one line of the admin category list.
type categoryRow struct {
	category.Item
	Position int
	Default  bool
	Count    int64 // expenses stored under this name, whatever the list says
}

func (s *Server) handleAdminCategories(w http.ResponseWriter, r *http.Request) {
	s.renderCategories(w, r, http.StatusOK, "")
}

func (s *Server) renderCategories(w http.ResponseWriter, r *http.Request, status int, errMsg string) {
	ctx, cancel := ctxTimeout(r)
	defer cancel()
	counts, err := s.Store.CategoryCounts(ctx)
	if err != nil { // cov:ignore store-fault: a read that fails only on a broken database
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	byKey := make(map[string]int64, len(counts))
	for name, n := range counts {
		byKey[category.Key(name)] += n
	}
	cats := s.Svc.Categories(ctx)
	rows := make([]categoryRow, 0, len(cats.Items))
	for i, it := range cats.Items {
		rows = append(rows, categoryRow{Item: it, Position: i + 1,
			Default: cats.IsDefault(it.Name), Count: byKey[category.Key(it.Name)]})
	}
	s.renderErr(w, r, "admin_categories", "title.admin_categories", map[string]any{
		"Rows": rows, "Rev": cats.Rev, "MaxName": category.MaxName,
	}, status, errMsg)
}

func (s *Server) handleCategoryCreate(w http.ResponseWriter, r *http.Request) {
	s.changeCategories(w, r, func(ctx context.Context, actorID, rev int64) error {
		return s.Svc.AddCategory(ctx, actorID, rev, r.FormValue("new_name"), r.FormValue("emoji"))
	})
}

func (s *Server) handleCategoryUpdate(w http.ResponseWriter, r *http.Request) {
	s.changeCategories(w, r, func(ctx context.Context, actorID, rev int64) error {
		// Anything but a number leaves the entry where it is.
		pos, _ := strconv.Atoi(r.FormValue("position"))
		return s.Svc.UpdateCategory(ctx, actorID, rev, category.Edit{
			Name: r.FormValue("name"), NewName: r.FormValue("new_name"), Emoji: r.FormValue("emoji"),
			Position: pos, Default: r.FormValue("default") == "1",
			KeepOld: r.FormValue("rename_existing") != "1",
		})
	})
}

func (s *Server) handleCategoryRemove(w http.ResponseWriter, r *http.Request) {
	s.changeCategories(w, r, func(ctx context.Context, actorID, rev int64) error {
		return s.Svc.RemoveCategory(ctx, actorID, rev, r.FormValue("name"), r.FormValue("move_to"))
	})
}

// changeCategories runs one change against the list revision the form was
// rendered from, and answers with the list: a redirect when it was saved, the
// page with the reason when it was not.
func (s *Server) changeCategories(w http.ResponseWriter, r *http.Request, change func(ctx context.Context, actorID, rev int64) error) {
	ctx, cancel := ctxTimeout(r)
	defer cancel()
	rev, ok := atoi64(r.FormValue("rev"))
	if !ok {
		rev = -1 // matches no saved list, so a form without one fails closed
	}
	err := change(ctx, s.currentUser(r).ID, rev)
	if err == nil {
		s.redirectFlash(w, r, "/admin/categories", "flash.categories_saved")
		return
	}
	status := http.StatusBadRequest
	if errors.Is(err, service.ErrCategoriesChanged) {
		status = http.StatusConflict
	}
	s.renderCategories(w, r, status, s.tr(r, "err.category_save")+": "+err.Error())
}

// formCategory is the category to show on an expense form handed back with an
// error: what was submitted if it can be saved, else fallback.
func (s *Server) formCategory(ctx context.Context, submitted, fallback string) string {
	if it, ok := s.Svc.Categories(ctx).Find(submitted); ok {
		return it.Name
	}
	return fallback
}
