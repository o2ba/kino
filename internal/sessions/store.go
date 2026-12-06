package sessions

import (
	"context"
	"errors"
	"fmt"

	"cloud.google.com/go/storage"
)

var ErrNotFound = errors.New("no session is stored for this review")

const sessionIDKey = "kino-session-id"

// Store keeps each review's Claude Code transcripts in Cloud Storage, so a later job can resume the session.
type Store struct {
	client *storage.Client
	bucket *storage.BucketHandle
}

func New(ctx context.Context, bucket string) (*Store, error) {
	client, err := storage.NewClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("create storage client: %w", err)
	}
	return &Store{client: client, bucket: client.Bucket(bucket)}, nil
}

func (s *Store) Close() error {
	return s.client.Close()
}

func Key(repo string, reviewID int64) string {
	return fmt.Sprintf("%s/reviews/%d.tar.gz", repo, reviewID)
}

func (s *Store) Save(ctx context.Context, key, sessionID, dir string) error {
	w := s.bucket.Object(key).NewWriter(ctx)
	w.ContentType = "application/gzip"
	w.Metadata = map[string]string{sessionIDKey: sessionID}
	if err := writeArchive(w, dir); err != nil {
		w.Close()
		return fmt.Errorf("save session %s: %w", key, err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("save session %s: %w", key, err)
	}
	return nil
}

// Restore unpacks the stored transcripts into dir and returns the session ID, or ErrNotFound.
func (s *Store) Restore(ctx context.Context, key, dir string) (string, error) {
	r, err := s.bucket.Object(key).NewReader(ctx)
	if errors.Is(err, storage.ErrObjectNotExist) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("restore session %s: %w", key, err)
	}
	defer r.Close()
	attrs, err := s.bucket.Object(key).Attrs(ctx)
	if err != nil {
		return "", fmt.Errorf("restore session %s: %w", key, err)
	}
	id := attrs.Metadata[sessionIDKey]
	if id == "" {
		return "", fmt.Errorf("restore session %s: no session ID in its metadata", key)
	}
	if err := readArchive(r, dir); err != nil {
		return "", fmt.Errorf("restore session %s: %w", key, err)
	}
	return id, nil
}
