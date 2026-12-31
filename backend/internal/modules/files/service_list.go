// Files service, part 2: filtered listing (explorer), the lightweight
// sidebar folder tree, and tag embedding for list items.
package files

import (
	"context"
	"strings"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
)

// ListInput is the normalised GET /files query.
type ListInput struct {
	ParentID *string
	View     string
	Type     string
	Modified string
	TagID    string
	Q        string
	Sort     string
	Order    string
	Limit    int
	Offset   int
}

// List returns the explorer payload: items, breadcrumbs, footer summary,
// and the user's trash count (sidebar badge).
func (s *Service) List(ctx context.Context, user *authctx.User, in ListInput) (*ListPayload, error) {
	view := normaliseView(in.View)
	q := ListQuery{
		UserID: user.ID, ParentID: in.ParentID, View: view,
		Type: in.Type, Modified: in.Modified, TagID: in.TagID,
		Search: strings.TrimSpace(in.Q), Sort: in.Sort, Order: in.Order,
		Limit: in.Limit, Offset: in.Offset,
	}
	if view == "recent" && q.Sort == "" {
		q.Sort, q.Order = "updated_at", "desc"
	}

	items, err := s.repo.List(ctx, q)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	summary, err := s.repo.Summary(ctx, q)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	trashCount, err := s.repo.CountTrash(ctx, user.ID)
	if err != nil {
		return nil, apierr.Internal(err)
	}

	// Breadcrumbs only make sense for the scoped "all files" view.
	crumbs := []BreadcrumbCrumb{}
	if view == "all" {
		crumbs, err = s.repo.Breadcrumbs(ctx, user.ID, in.ParentID)
		if err != nil {
			return nil, apierr.Internal(err)
		}
	}

	// Embed tags when the tags module is wired.
	if s.tags != nil && len(items) > 0 {
		byFile, terr := s.tags.TagsByFile(ctx, user.ID)
		if terr == nil {
			for i := range items {
				if t, ok := byFile[items[i].ID]; ok {
					items[i].Tags = t
				}
			}
		}
	}

	return &ListPayload{
		Items:       items,
		Breadcrumbs: crumbs,
		Summary:     summary,
		TrashCount:  trashCount,
	}, nil
}

func normaliseView(v string) string {
	switch v {
	case "recent", "favorites", "trash":
		return v
	default:
		return "all"
	}
}

// TreePayload is the GET /files/tree response body.
type TreePayload struct {
	Tree       []TreeNode `json:"tree"`
	TrashCount int        `json:"trash_count"`
}

// Tree returns the nested sidebar folder tree (live folders only).
func (s *Service) Tree(ctx context.Context, user *authctx.User) (*TreePayload, error) {
	folders, err := s.repo.AllFolders(ctx, user.ID)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	trashCount, err := s.repo.CountTrash(ctx, user.ID)
	if err != nil {
		return nil, apierr.Internal(err)
	}

	type node struct {
		f        File
		children []*node
	}
	byID := make(map[string]*node, len(folders))
	roots := make([]*node, 0, len(folders))
	for _, f := range folders {
		byID[f.ID] = &node{f: f}
	}
	for _, f := range folders {
		n := byID[f.ID]
		if f.ParentID != nil {
			if p, ok := byID[*f.ParentID]; ok {
				p.children = append(p.children, n)
				continue
			}
		}
		roots = append(roots, n) // root-level or orphaned (parent trashed) → top
	}

	var build func(ns []*node) []TreeNode
	build = func(ns []*node) []TreeNode {
		out := make([]TreeNode, 0, len(ns))
		for _, n := range ns {
			out = append(out, TreeNode{
				ID:          n.f.ID,
				ParentID:    n.f.ParentID,
				Name:        n.f.Name,
				HasChildren: len(n.children) > 0,
				Children:    build(n.children),
			})
		}
		return out
	}
	return &TreePayload{Tree: build(roots), TrashCount: trashCount}, nil
}
