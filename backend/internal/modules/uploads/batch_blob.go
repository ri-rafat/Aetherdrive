// Blob persistence for the Phase 11A small-file batch endpoint.
package uploads

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"

	"aetherdrive/internal/modules/files"
	"aetherdrive/internal/pkg/cryptostream"
	"aetherdrive/internal/pkg/store"
)

type batchBlobMeta struct {
	SHA256         string
	EncAlg         string
	EncKeyWrapped  string
	EncNoncePrefix string
	EncAAD         string
}

func (s *Service) storeBatchBlob(ctx context.Context, userID, fileID, filename string, data []byte) (batchBlobMeta, error) {
	var meta batchBlobMeta
	sum := sha256.Sum256(data)
	meta.SHA256 = hex.EncodeToString(sum[:])

	dir := filepath.Join(s.storageRoot, userID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return meta, err
	}
	path := filepath.Join(dir, fileID)

	encOn := false
	compOn := true
	if s.settings != nil {
		if v, err := s.settings.BoolSetting(ctx, store.KeyEncryptionAtRest); err == nil {
			encOn = v
		}
		if v, err := s.settings.BoolSetting(ctx, store.KeyCompressionEnabled); err == nil {
			compOn = v
		}
	}
	if !encOn {
		return meta, writePlainBlob(path, data)
	}
	if s.keys == nil {
		return meta, os.ErrInvalid
	}
	dek, prefix, wrapped, err := s.keys.GenerateFileMaterial()
	if err != nil {
		return meta, err
	}
	meta.EncKeyWrapped = wrapped
	meta.EncNoncePrefix = cryptostream.NoncePrefixToHex(prefix)
	meta.EncAAD = fileID

	if compOn && len(data) > 0 && cryptostream.ShouldCompress(filename, files.GuessMime(filename)) {
		meta.EncAlg = cryptostream.AlgorithmZ
		fh, cerr := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
		if cerr != nil {
			return meta, cerr
		}
		_ = fh.Close()
		w, werr := cryptostream.NewZWriter(path, dek, prefix, meta.EncAAD, int64(len(data)), true)
		if werr != nil {
			cleanupBlob(path)
			return meta, werr
		}
		if _, werr = w.WriteChunkAt(0, bytes.NewReader(data), int64(len(data))); werr != nil {
			cleanupBlob(path)
			return meta, werr
		}
		if _, werr = w.Finish(); werr != nil {
			cleanupBlob(path)
			return meta, werr
		}
		return meta, nil
	}

	meta.EncAlg = cryptostream.Algorithm
	fh, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
	if err != nil {
		return meta, err
	}
	_, werr := cryptostream.EncryptStreamToFile(fh, dek, prefix, meta.EncAAD, bytes.NewReader(data))
	cerr := fh.Close()
	if werr != nil {
		cleanupBlob(path)
		return meta, werr
	}
	if cerr != nil {
		cleanupBlob(path)
		return meta, cerr
	}
	return meta, nil
}

func writePlainBlob(path string, data []byte) error {
	fh, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
	if err != nil {
		return err
	}
	_, werr := fh.Write(data)
	cerr := fh.Close()
	if werr != nil {
		cleanupBlob(path)
		return werr
	}
	if cerr != nil {
		cleanupBlob(path)
		return cerr
	}
	return nil
}

func cleanupBlob(path string) {
	_ = os.Remove(path)
	_ = os.Remove(path + ".zidx")
}
