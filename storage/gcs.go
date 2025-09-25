package storage

import (
	"context"
	"fmt"
	"io"

	"cloud.google.com/go/storage"
	"google.golang.org/api/iterator"
)

type gcsstore struct {
	bucket string
	client *storage.Client
	ctx    context.Context
}

type gcsitem struct {
	bucket string
	key    string
	store  *gcsstore
}

func (i gcsitem) Key() string {
	return i.key
}

func (i gcsitem) PublicURL() string {
	return fmt.Sprintf("https://storage.googleapis.com/%s/%s", i.bucket, i.key)
}

func (i gcsitem) Contents() (io.ReadCloser, error) {
	obj := i.store.client.Bucket(i.bucket).Object(i.key)
	return obj.NewReader(i.store.ctx)
}

func (s *gcsstore) Add(key string, r io.ReadSeeker) (Item, error) {
	obj := s.client.Bucket(s.bucket).Object(key)
	w := obj.NewWriter(s.ctx)

	if _, err := io.Copy(w, r); err != nil {
		w.Close()
		return nil, err
	}

	if err := w.Close(); err != nil {
		return nil, err
	}

	item := gcsitem{bucket: s.bucket, key: key, store: s}
	return item, nil
}

func (s *gcsstore) Get(key string) (Item, error) {
	obj := s.client.Bucket(s.bucket).Object(key)
	_, err := obj.Attrs(s.ctx)
	return gcsitem{bucket: s.bucket, key: key, store: s}, err
}

func (s *gcsstore) Remove(key string) error {
	obj := s.client.Bucket(s.bucket).Object(key)
	return obj.Delete(s.ctx)
}

func (s *gcsstore) List() ([]Item, error) {
	query := &storage.Query{}
	it := s.client.Bucket(s.bucket).Objects(s.ctx, query)

	var items []Item
	for {
		attrs, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		items = append(items, gcsitem{bucket: s.bucket, key: attrs.Name, store: s})
	}
	return items, nil
}

// GCSConfig structure
type GCSConfig struct {
	Bucket string
}

// GCS inits a GCS storage
func GCS(config GCSConfig) (Store, error) {
	ctx := context.Background()

	var client *storage.Client
	var err error

	// Use default credentials (environment variables, metadata service, etc.)
	client, err = storage.NewClient(ctx)
	// client, err = storage.NewClient(ctx, option.WithCredentialsJSON(config.CredentialsJSON))
	// client, err = storage.NewClient(ctx, option.WithCredentialsFile(config.CredentialsFile))

	if err != nil {
		return nil, err
	}

	return &gcsstore{
		client: client,
		bucket: config.Bucket,
		ctx:    ctx,
	}, nil
}
