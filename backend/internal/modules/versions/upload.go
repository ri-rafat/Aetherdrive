// Versions service, raw-body upload: POST /files/{id}/versions streams the
// request body straight into a fresh encrypted blob (64 KB blocks, zero
// RAM) and swaps it in as the new live content — snapshotting the previous
// blob into file_versions first (when retention > 0).
package versions

import (
	"net/http"

	"aetherdrive/internal/modules/files"
	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
)

// UploadNewVersion replaces the live content of fileID with the raw request
// body. Returns the updated file row.
func (s *Service) UploadNewVersion(req *http.Request, user *authctx.User, fileID string) (*files.File, error) {
	ctx := req.Context()
	f, err := s.fileSvc.GetFile(ctx, user.ID, fileID)
	if err != nil {
		return nil, err
	}
	if f.IsFolder {
		return nil, apierr.BadRequest("bad_request", "folders have no versions")
	}
	if f.TrashedAt != nil {
		return nil, apierr.Conflict("already_trashed", "item is in the trash — restore it first")
	}

	ingest, err := s.fileSvc.IngestUploadBody(ctx, user, f.Name, req.Body, req.ContentLength)
	if err != nil {
		return nil, err
	}
	out, err := s.fileSvc.OverwriteExistingFile(ctx, user, files.OverwriteParams{
		FileID: f.ID, StorageKey: ingest.StorageKey, SizeBytes: ingest.SizeBytes,
		MimeType: ingest.MimeType, SHA256: ingest.SHA256,
		EncAlg: ingest.EncAlg, EncKeyWrapped: ingest.EncKeyWrapped,
		EncNoncePrefix: ingest.EncNoncePrefix, EncAAD: ingest.EncAAD,
		Source: "owner",
	})
	if err != nil {
		s.fileSvc.RemoveBlobByKey(ctx, user.ID, ingest.StorageKey)
		return nil, err
	}
	return out, nil
}
