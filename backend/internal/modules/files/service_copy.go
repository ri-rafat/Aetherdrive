// Files service, part 4: quota-checked, fully streamed recursive copy
// (folders copy skeleton-first, then 32KB-streamed blobs — zero RAM).
package files

import (
	"context"
	"strings"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/quota"
)

// CopyInput is the POST /files/copy body.
type CopyInput struct {
	IDs      []string    `json:"ids"`
	ParentID *MoveTarget `json:"parent_id"`
}

// Copy duplicates files (and folders, recursively) into the target folder.
// The hard quota is checked up front for the full byte total; every blob is
// then streamed with a 32KB buffer — never through RAM.
func (s *Service) Copy(ctx context.Context, user *authctx.User, in CopyInput) ([]File, error) {
	if len(in.IDs) == 0 || len(in.IDs) > 200 {
		return nil, apierr.BadRequest("bad_request", "ids must contain 1-200 items")
	}
	if err := s.validateParent(ctx, user.ID, in.ParentID.ID); err != nil {
		return nil, err
	}

	total := int64(0)
	sources := make([]*File, 0, len(in.IDs))
	for _, id := range in.IDs {
		f, err := s.mustGet(ctx, user.ID, id)
		if err != nil {
			return nil, err
		}
		if f.TrashedAt != nil {
			return nil, apierr.BadRequest("bad_request", "restore items from the trash before copying")
		}
		sources = append(sources, f)
		n, err := s.subtreeSize(ctx, user.ID, f)
		if err != nil {
			return nil, err
		}
		total += n
	}
	used, limit, err := quota.UsedAndQuota(ctx, s.readDB, user.ID)
	if err != nil {
		return nil, err
	}
	if err := quota.Check(used, 0, total, limit); err != nil {
		return nil, err
	}

	out := make([]File, 0, len(sources))
	for _, f := range sources {
		name, err := s.nextAvailableName(ctx, user.ID, in.ParentID.ID, f.Name)
		if err != nil {
			return nil, err
		}
		f.Name = name
		copied, err := s.copyNode(ctx, user, f, in.ParentID.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, *copied)
	}
	s.settings.LogActivity(ctx, user.ID, "files.copy", strings.Join(in.IDs, ","), "")
	return out, nil
}

// subtreeSize sums the bytes of a file or an entire live folder subtree.
func (s *Service) subtreeSize(ctx context.Context, userID string, f *File) (int64, error) {
	if !f.IsFolder {
		return f.SizeBytes, nil
	}
	nodes, err := s.repo.Subtree(ctx, userID, f.ID)
	if err != nil {
		return 0, apierr.Internal(err)
	}
	var total int64
	for _, n := range nodes {
		if !n.IsFolder && n.TrashedAt == nil {
			total += n.SizeBytes
		}
	}
	return total, nil
}

// copyNode duplicates one node under parentID. Files stream straight to
// their new ULID blob path; folders copy skeleton-first (old→new id
// mapping), then stream every child blob into its mapped parent.
func (s *Service) copyNode(ctx context.Context, user *authctx.User, src *File, parentID *string) (*File, error) {
	if !src.IsFolder {
		return s.copyFileNode(ctx, user, src, parentID)
	}

	now := nowUTC()
	rootID, err := newID()
	if err != nil {
		return nil, err
	}
	root := &File{
		ID: rootID, UserID: user.ID, ParentID: parentID, Name: src.Name,
		IsFolder: true, CreatedAt: now, UpdatedAt: now,
	}
	if err := s.repo.Insert(ctx, root); err != nil {
		return nil, mapConstraint(err)
	}

	nodes, err := s.repo.Subtree(ctx, user.ID, src.ID)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	mapping := map[string]string{src.ID: rootID}
	for progress := true; progress; {
		progress = false
		for i := range nodes {
			n := &nodes[i]
			if n.ID == src.ID || n.TrashedAt != nil {
				continue
			}
			if _, done := mapping[n.ID]; done || n.ParentID == nil {
				continue
			}
			newParent, ok := mapping[*n.ParentID]
			if !ok {
				continue // parent not created yet — next pass
			}
			np := newParent
			if n.IsFolder {
				child, cerr := s.copyFolderSkeleton(ctx, user, n, &np)
				if cerr != nil {
					return nil, cerr
				}
				mapping[n.ID] = child.ID
			} else {
				f, cerr := s.copyFileNode(ctx, user, n, &np)
				if cerr != nil {
					return nil, cerr
				}
				mapping[n.ID] = f.ID
			}
			progress = true
		}
	}
	return root, nil
}

// copyFolderSkeleton creates an empty duplicate folder row.
func (s *Service) copyFolderSkeleton(ctx context.Context, user *authctx.User, src *File, parentID *string) (*File, error) {
	id, err := newID()
	if err != nil {
		return nil, err
	}
	now := nowUTC()
	f := &File{
		ID: id, UserID: user.ID, ParentID: parentID, Name: src.Name,
		IsFolder: true, CreatedAt: now, UpdatedAt: now,
	}
	if err := s.repo.Insert(ctx, f); err != nil {
		return nil, mapConstraint(err)
	}
	return f, nil
}

// copyFileNode streams one file blob to a fresh ULID path and inserts its row.
func (s *Service) copyFileNode(ctx context.Context, user *authctx.User, src *File, parentID *string) (*File, error) {
	id, err := newID()
	if err != nil {
		return nil, err
	}
	now := nowUTC()
	f := &File{
		ID: id, UserID: user.ID, ParentID: parentID, Name: src.Name,
		StorageKey: id, SizeBytes: src.SizeBytes, MimeType: src.MimeType,
		SHA256: src.SHA256, CreatedAt: now, UpdatedAt: now,
	}
	srcPath := s.blobPath(user.ID, src.StorageKey)
	dstPath := s.blobPath(user.ID, id)
	if err := s.copyFileBlob(ctx, src, id, srcPath, dstPath, f); err != nil {
		removeBlob(dstPath)
		return nil, apierr.Internal(err)
	}
	if err := s.repo.Insert(ctx, f); err != nil {
		removeBlob(dstPath)
		return nil, mapConstraint(err)
	}
	return f, nil
}
