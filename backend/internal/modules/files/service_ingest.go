// Files service, raw-body ingest (Phase 5B): stream an incoming HTTP body
// (WebDAV PUT, POST /files/{id}/versions) straight into a fresh encrypted
// blob in 64 KB blocks — zero full-body RAM. Enforces the Windows filename
// rule, blocked extensions, max_file_size_mb, and the hard user quota
// before a single byte is committed.
package files

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/cryptostream"
	"aetherdrive/internal/pkg/idgen"
	"aetherdrive/internal/pkg/quota"
	"aetherdrive/internal/pkg/store"
)

// IngestResult describes the committed blob awaiting a row insert/swap.
type IngestResult struct {
	StorageKey     string
	SizeBytes      int64
	SHA256         string
	MimeType       string
	EncAlg         string
	EncKeyWrapped  string
	EncNoncePrefix string
	EncAAD         string
}

// ingestBodyLimit is the streaming guard when Content-Length is unknown.
const ingestBodyLimit = 50 * 1024 * 1024 * 1024 // 50 GB ceiling

// IngestUploadBody validates the name/size/policy guards, streams the body
// into a new ULID blob (AES-256-GCM when encryption_at_rest is on), and
// returns the blob metadata. The blob is committed at its final path via
// tmp+rename; callers delete it (RemoveBlobByKey) when the row write fails.
func (s *Service) IngestUploadBody(ctx context.Context, user *authctx.User, filename string, body io.Reader, declaredSize int64) (*IngestResult, error) {
	name := strings.TrimSpace(filename)
	if err := s.validateFileName(name); err != nil {
		return nil, err
	}
	if err := s.checkExtensionPolicy(name); err != nil {
		return nil, err
	}
	if err := s.checkSizePolicy(ctx, user, name, declaredSize); err != nil {
		return nil, err
	}

	key, err := idgen.NewULID()
	if err != nil {
		return nil, apierr.Internal(err)
	}
	if err := os.MkdirAll(s.userDir(user.ID), 0o750); err != nil {
		return nil, apierr.Internal(err)
	}
	tmpPath := filepath.Join(s.dataDir, "tmp", "uploads", "ingest-"+key+".part")
	if err := os.MkdirAll(filepath.Dir(tmpPath), 0o750); err != nil {
		return nil, apierr.Internal(err)
	}
	out, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
	if err != nil {
		return nil, apierr.Internal(err)
	}

	res := &IngestResult{StorageKey: key, MimeType: guessMime(name)}
	hasher := sha256.New()
	limited := io.Reader(&countingReader{r: body, max: ingestSizeLimit(declaredSize)})
	if s.encryptionEnabled(ctx) && s.keys != nil {
		dek, prefix, info, merr := s.newEncryptionInfo(key)
		if merr != nil {
			out.Close()
			_ = os.Remove(tmpPath)
			return nil, apierr.Internal(merr)
		}
		n, werr := cryptostream.EncryptStreamToFile(out, dek, prefix, info.AAD, io.TeeReader(limited, hasher))
		res.SizeBytes, res.EncAlg, res.EncKeyWrapped = n, info.Alg, info.KeyWrapped
		res.EncNoncePrefix, res.EncAAD = info.NoncePrefix, info.AAD
		if werr != nil {
			out.Close()
			_ = os.Remove(tmpPath)
			return nil, mapIngestError(werr)
		}
	} else {
		n, werr := io.Copy(out, io.TeeReader(limited, hasher))
		res.SizeBytes = n
		if werr != nil {
			out.Close()
			_ = os.Remove(tmpPath)
			return nil, mapIngestError(werr)
		}
	}
	if derr := out.Close(); derr != nil {
		_ = os.Remove(tmpPath)
		return nil, apierr.Internal(derr)
	}
	if err := os.Rename(tmpPath, s.blobPath(user.ID, key)); err != nil {
		_ = os.Remove(tmpPath)
		return nil, apierr.Internal(err)
	}
	res.SHA256 = hex.EncodeToString(hasher.Sum(nil))
	return res, nil
}

// ingestSizeLimit caps the streamed body: the declared size when known,
// otherwise the admin max_file_size_mb (or the 50 GB hard ceiling).
func ingestSizeLimit(declared int64) int64 {
	if declared > 0 {
		return declared + 1 // one probe byte to reject over-long bodies
	}
	return ingestBodyLimit
}

func mapIngestError(err error) error {
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "body too large") {
		return apierr.New(413, "FILE_TOO_LARGE", "file exceeds the maximum allowed size")
	}
	return apierr.Internal(err)
}

// checkExtensionPolicy applies the admin blocked_extensions guard.
func (s *Service) checkExtensionPolicy(name string) error {
	if s.settings == nil {
		return nil
	}
	blocked, err := s.settings.Setting(context.Background(), store.KeyBlockedExtensions)
	if err != nil {
		return nil
	}
	ext := strings.ToLower(filepath.Ext(name))
	if ext == "" {
		return nil
	}
	for _, part := range strings.Split(blocked, ",") {
		if strings.ToLower(strings.TrimSpace(part)) == ext {
			return apierr.New(403, "EXTENSION_BLOCKED",
				"files with extension "+ext+" are blocked by the administrator")
		}
	}
	return nil
}

// checkSizePolicy enforces max_file_size_mb + the hard quota for the
// incoming body (declared size when known).
func (s *Service) checkSizePolicy(ctx context.Context, user *authctx.User, name string, declared int64) error {
	if s.settings != nil {
		maxStr, err := s.settings.Setting(ctx, store.KeyMaxFileSizeMB)
		if err == nil {
			maxMB, _ := strconv.ParseInt(strings.TrimSpace(maxStr), 10, 64)
			if maxMB > 0 && declared > maxMB*1024*1024 {
				return apierr.New(413, "FILE_TOO_LARGE",
					fmt.Sprintf("file exceeds the maximum allowed size of %d MB", maxMB))
			}
		}
	}
	if declared <= 0 {
		return nil
	}
	used, limit, err := quota.UsedAndQuota(ctx, s.readDB, user.ID)
	if err != nil {
		return err
	}
	return quota.Check(used, 0, declared, limit)
}

// countingReader fails once more than max bytes were read.
type countingReader struct {
	r   io.Reader
	n   int64
	max int64
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	if c.n > c.max {
		return n, fmt.Errorf("body too large (limit %d bytes)", c.max)
	}
	return n, err
}
