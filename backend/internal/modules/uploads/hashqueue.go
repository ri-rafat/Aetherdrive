// Bounded 1-worker background SHA-256 queue. Completion enqueues a job and
// returns immediately; the single worker streams the blob through a 64 KB
// buffer and writes the digest to files.sha256. Encrypted blobs are hashed
// over their decrypted plaintext via cryptostream.ReadSeeker so the stored
// digest is always the true plaintext SHA-256.
package uploads

import (
	"log"
	"sync"

	"aetherdrive/internal/pkg/cryptostream"
)

type hashJob struct {
	userID         string
	fileID         string
	path           string
	encAlg         string
	encKeyWrapped  string
	encNoncePrefix string
	encAAD         string
	plainSize      int64
}

// HashQueue processes hashing jobs on ONE fixed goroutine.
type HashQueue struct {
	mu    sync.Mutex
	jobs  []hashJob
	wake  chan struct{}
	apply func(userID, fileID, sha string)
	keys  *cryptostream.KeyManager
}

// NewHashQueue starts the single worker goroutine.
func NewHashQueue(keys *cryptostream.KeyManager, apply func(userID, fileID, sha string)) *HashQueue {
	q := &HashQueue{wake: make(chan struct{}, 1), apply: apply, keys: keys}
	go q.run()
	return q
}

// Enqueue appends a job without blocking the caller.
func (q *HashQueue) Enqueue(userID, fileID, path, encAlg, encKeyWrapped, encNoncePrefix, encAAD string, plainSize int64) {
	q.mu.Lock()
	q.jobs = append(q.jobs, hashJob{
		userID: userID, fileID: fileID, path: path,
		encAlg: encAlg, encKeyWrapped: encKeyWrapped, encNoncePrefix: encNoncePrefix,
		encAAD: encAAD, plainSize: plainSize,
	})
	q.mu.Unlock()
	select {
	case q.wake <- struct{}{}:
	default:
	}
}

func (q *HashQueue) pop() (hashJob, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.jobs) == 0 {
		return hashJob{}, false
	}
	j := q.jobs[0]
	q.jobs = q.jobs[1:]
	return j, true
}

func (q *HashQueue) run() {
	for {
		job, ok := q.pop()
		if !ok {
			<-q.wake
			continue
		}
		var (
			sum string
			err error
		)
		if job.encAlg != "" {
			sum, err = FileSHA256Encrypted(job.path, job.encAlg, q.keys, job.encKeyWrapped,
				job.encNoncePrefix, job.encAAD, job.plainSize)
		} else {
			sum, err = FileSHA256(job.path)
		}
		if err != nil {
			log.Printf("uploads: sha256 job for %s failed: %v", job.fileID, err)
			continue
		}
		q.apply(job.userID, job.fileID, sum)
	}
}

// Len reports the number of queued (not yet started) jobs.
func (q *HashQueue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.jobs)
}
