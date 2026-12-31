// zchunks.go — session-scoped -z writer management (Phase 6A). Split from
// chunks.go for the 300-line budget. Exactly one ZWriter per upload session
// lives in Service.zWriters; after a server restart a fresh writer reloads
// the durable sidecar index (cryptostream.ZWriter.loadSidecar), so Finish
// can still seal the trailer for chunks received before the restart.
package uploads

import (
	"errors"
	"io"

	"aetherdrive/internal/modules/files"
	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/cryptostream"
)

// zHolder pairs a -z sequential writer with its creation error so concurrent
// chunk PUTs share exactly one compression index per session.
type zHolder struct {
	w   *cryptostream.ZWriter
	err error
}

// zWriterFor returns the session's shared ZWriter, creating it on first use
// (new writers transparently reload any persisted sidecar index).
func (s *Service) zWriterFor(sess *Session) (*cryptostream.ZWriter, error) {
	if s.keys == nil {
		return nil, errors.New("master key not loaded")
	}
	s.zMu.Lock()
	defer s.zMu.Unlock()
	if h, ok := s.zWriters.Load(sess.ID); ok {
		holder := h.(*zHolder)
		if holder.err != nil {
			return nil, holder.err
		}
		return holder.w, nil
	}
	dek, err := s.keys.UnwrapDEK(sess.EncKeyWrapped)
	if err != nil {
		return nil, err
	}
	prefix, perr := cryptostream.NoncePrefixFromHex(sess.EncNoncePrefix)
	if perr != nil {
		return nil, perr
	}
	compress := cryptostream.ShouldCompress(sess.Filename, files.GuessMime(sess.Filename))
	w, werr := cryptostream.NewZWriter(sess.TempPath, dek, prefix, sess.EncAAD, sess.TotalSize, compress)
	if werr != nil {
		s.zWriters.Store(sess.ID, &zHolder{err: werr})
		return nil, werr
	}
	s.zWriters.Store(sess.ID, &zHolder{w: w})
	return w, nil
}

// writeZChunk routes one chunk through the session's selective-compression
// writer (Phase 6A "aes-256-gcm-64k-z" layout with trailer block index).
// Only single-chunk sessions are routed here (see service_init.go), so
// parallel multi-chunk uploads never touch the sequential-append layout.
func (s *Service) writeZChunk(sess *Session, offset, expected int64, body io.Reader) (int64, error) {
	w, err := s.zWriterFor(sess)
	if err != nil {
		return 0, err
	}
	return w.WriteChunkAt(offset, body, expected)
}

// finishZWriter seals the trailer index + footer into the .part file and
// drops the in-memory compression index for the session. After a restart
// the writer is recreated from the durable sidecar, so completing an upload
// whose chunks all arrived before the restart still works; if the sidecar
// is genuinely absent, Finish reports the missing blocks honestly.
func (s *Service) finishZWriter(sess *Session) error {
	w, err := s.zWriterFor(sess)
	if err != nil {
		return apierr.Internal(err)
	}
	if _, err := w.Finish(); err != nil {
		return apierr.Conflict("upload_incomplete", err.Error())
	}
	s.zWriters.Delete(sess.ID)
	return nil
}
