// Phase 11A: POST /api/v1/uploads/batch — small-file batch upload.
package uploads

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"aetherdrive/internal/modules/files"
	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/diskfree"
	"aetherdrive/internal/pkg/idgen"
	"aetherdrive/internal/pkg/quota"
	"aetherdrive/internal/pkg/response"
)

const (
	maxBatchFiles    = 30
	maxBatchFileSize = 512 * 1024
	maxBatchRequest  = 12 << 20
)

// BatchManifestItem is one entry in the multipart manifest JSON.
type BatchManifestItem struct {
	Field    string  `json:"field"`
	ParentID *string `json:"parent_id"`
	Filename string  `json:"filename"`
	MimeType string  `json:"mime_type"`
}

// BatchItemResult reports one uploaded or rejected file.
type BatchItemResult struct {
	Field     string `json:"field"`
	Filename  string `json:"filename"`
	OK        bool   `json:"ok"`
	FileID    string `json:"file_id,omitempty"`
	SizeBytes int64  `json:"size_bytes"`
	Error     string `json:"error,omitempty"`
}

// BatchResult is the endpoint response body.
type BatchResult struct {
	Uploaded               int               `json:"uploaded"`
	Failed                 int               `json:"failed"`
	Items                  []BatchItemResult `json:"items"`
	RecommendedConcurrency int               `json:"recommended_concurrency"`
}

type pendingBatch struct {
	idx      int
	item     BatchManifestItem
	name     string
	parentID *string
	data     []byte
}

// Batch handles POST /api/v1/uploads/batch.
func (h *Handler) Batch(w http.ResponseWriter, req *http.Request) {
	user, _ := authctx.FromContext(req.Context())
	req.Body = http.MaxBytesReader(w, req.Body, maxBatchRequest)
	if err := req.ParseMultipartForm(maxBatchRequest); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) || strings.Contains(strings.ToLower(err.Error()), "too large") {
			apierr.Write(w, apierr.New(413, "BATCH_TOO_LARGE", "batch exceeds the 12 MB request limit"))
			return
		}
		apierr.Write(w, apierr.BadRequest("bad_request", "invalid multipart body"))
		return
	}
	defer req.MultipartForm.RemoveAll()

	var manifest []BatchManifestItem
	if err := json.Unmarshal([]byte(req.FormValue("manifest")), &manifest); err != nil {
		apierr.Write(w, apierr.BadRequest("bad_request", "manifest must be a JSON array"))
		return
	}
	if len(manifest) == 0 || len(manifest) > maxBatchFiles {
		apierr.Write(w, apierr.BadRequest("bad_request", "batch must contain 1-30 files"))
		return
	}
	out, err := h.svc.batchUpload(req, user, manifest)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	out.RecommendedConcurrency = h.svc.concurrency(req.Context())
	response.OK(w, out)
}

func (s *Service) batchUpload(req *http.Request, user *authctx.User, manifest []BatchManifestItem) (*BatchResult, error) {
	ctx := req.Context()
	results := make([]BatchItemResult, len(manifest))
	seenFields := map[string]bool{}
	pending := make([]pendingBatch, 0, len(manifest))
	var total int64

	for i, item := range manifest {
		results[i] = BatchItemResult{Field: item.Field, Filename: item.Filename}
		fail := func(msg string) { results[i].Error = msg }
		if item.Field == "" || seenFields[item.Field] {
			fail("invalid or duplicate field")
			continue
		}
		seenFields[item.Field] = true
		headers := req.MultipartForm.File[item.Field]
		if len(headers) != 1 {
			fail("missing file part")
			continue
		}
		header := headers[0]
		if header.Size > maxBatchFileSize {
			fail("file exceeds the 512 KB batch limit")
			continue
		}
		name, err := validateFilename(item.Filename)
		if err != nil {
			fail(err.Error())
			continue
		}
		if err := s.checkUploadPolicy(ctx, name, header.Size); err != nil {
			fail(err.Error())
			continue
		}
		if err := s.checkWindowsFilename(ctx, name); err != nil {
			fail(err.Error())
			continue
		}
		parentID := normalizeBatchParent(item.ParentID)
		ok, err := s.filesSvc.FolderExists(ctx, user.ID, parentID)
		if err != nil {
			fail("folder lookup failed")
			continue
		}
		if !ok {
			fail("target folder does not exist")
			continue
		}
		fh, err := header.Open()
		if err != nil {
			fail("cannot read file part")
			continue
		}
		data, rerr := io.ReadAll(io.LimitReader(fh, maxBatchFileSize+1))
		_ = fh.Close()
		if rerr != nil {
			fail("cannot read file part")
			continue
		}
		if len(data) > maxBatchFileSize {
			fail("file exceeds the 512 KB batch limit")
			continue
		}
		total += int64(len(data))
		pending = append(pending, pendingBatch{idx: i, item: item, name: name, parentID: parentID, data: data})
	}

	if len(pending) == 0 {
		return finalizeBatchResult(results), nil
	}
	used, limit, err := quota.UsedAndQuota(req.Context(), s.readDB, user.ID)
	if err != nil {
		return nil, err
	}
	reserved, err := quota.Reserved(req.Context(), s.readDB, user.ID)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if err := quota.Check(used, reserved, total, limit); err != nil {
		return nil, err
	}
	free, _, err := diskfree.Statfs(s.dataDir)
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if free-total < DiskSafetyFloor {
		return nil, apierr.New(507, "insufficient_storage", "not enough free disk space (512 MB safety margin required)")
	}

	params := make([]files.BatchFinalizeParams, 0, len(pending))
	byField := make(map[string]pendingBatch, len(pending))
	for _, p := range pending {
		fileID, err := idgen.NewULID()
		if err != nil {
			results[p.idx].Error = "could not allocate file id"
			continue
		}
		meta, err := s.storeBatchBlob(ctx, user.ID, fileID, p.name, p.data)
		if err != nil {
			results[p.idx].Error = "could not store file"
			continue
		}
		p.item.MimeType = files.GuessMime(p.name)
		byField[p.item.Field] = p
		params = append(params, files.BatchFinalizeParams{
			Field: p.item.Field, ParentID: p.parentID, Name: p.name,
			StorageKey: fileID, SizeBytes: int64(len(p.data)),
			SHA256: meta.SHA256, MimeType: p.item.MimeType,
			EncAlg: meta.EncAlg, EncKeyWrapped: meta.EncKeyWrapped,
			EncNoncePrefix: meta.EncNoncePrefix, EncAAD: meta.EncAAD,
		})
		results[p.idx].FileID = fileID
	}
	if len(params) > 0 {
		finalized, err := s.filesSvc.FinalizeBatchUploadedFiles(ctx, user, params)
		if err != nil {
			return nil, err
		}
		for _, fr := range finalized {
			p, ok := byField[fr.Field]
			if !ok {
				continue
			}
			if fr.Err != nil {
				results[p.idx].Error = fr.Err.Error()
				results[p.idx].FileID = ""
				cleanupBlob(filepath.Join(s.storageRoot, user.ID, fr.ID))
				continue
			}
			results[p.idx].OK = true
			results[p.idx].SizeBytes = int64(len(p.data))
		}
	}
	return finalizeBatchResult(results), nil
}

func finalizeBatchResult(items []BatchItemResult) *BatchResult {
	out := &BatchResult{Items: items}
	for _, it := range items {
		if it.OK {
			out.Uploaded++
		} else {
			out.Failed++
		}
	}
	return out
}

func normalizeBatchParent(parent *string) *string {
	if parent == nil || strings.TrimSpace(*parent) == "" {
		return nil
	}
	v := strings.TrimSpace(*parent)
	return &v
}
