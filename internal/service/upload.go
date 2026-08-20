package service

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"campus-lost-found/internal/errs"
	"campus-lost-found/internal/model"
	"campus-lost-found/internal/store"
)

// uploadDir is the on-disk root for stored item images. It defaults to a
// private directory under the current working directory and may be overridden
// via SetUploadDir.
var uploadDir = "data/uploads"

// maxImageBytes caps a single image upload.
const maxImageBytes = 5 << 20

// SetUploadDir overrides the default image storage directory.
func SetUploadDir(dir string) {
	if dir == "" {
		return
	}
	uploadDir = dir
}

// MaxImageBytes returns the configured upload size limit.
func MaxImageBytes() int64 {
	return maxImageBytes
}

// SaveImage persists the given image bytes to disk and records metadata linked
// to the item. The returned Image carries a relative URL for serving it back.
func (s *Service) SaveImage(ctx context.Context, itemID int64, filename string, data []byte) (*model.Image, error) {
	if _, err := s.store.GetItem(ctx, itemID); err != nil {
		return nil, mapErr(err, "item")
	}
	if len(data) == 0 {
		return nil, errs.InvalidInput("empty image")
	}
	if int64(len(data)) > maxImageBytes {
		return nil, errs.InvalidInput("image too large")
	}

	safeName := sanitizeFilename(filename)
	storedName := fmt.Sprintf("%d_%s", itemID, safeName)
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		return nil, err
	}
	fullPath := filepath.Join(uploadDir, storedName)
	if err := os.WriteFile(fullPath, data, 0o644); err != nil {
		return nil, err
	}

	img := model.NewImage(itemID, storedName, int64(len(data)), nowTime())
	err := s.store.WithTx(ctx, func(ctx context.Context, tx store.Store) error {
		return tx.InsertImage(ctx, img)
	})
	if err != nil {
		_ = os.Remove(fullPath)
		return nil, err
	}
	return img, nil
}

// ListImages returns metadata for all images attached to an item.
func (s *Service) ListImages(ctx context.Context, itemID int64) ([]model.Image, error) {
	if _, err := s.store.GetItem(ctx, itemID); err != nil {
		return nil, mapErr(err, "item")
	}
	images, err := s.store.ListImages(ctx, itemID)
	if err != nil {
		return nil, err
	}
	model.NormalizeImageURLs(images)
	return images, nil
}

// OpenImage returns the stored bytes and metadata for a single image.
func (s *Service) OpenImage(ctx context.Context, id int64) (*model.Image, io.ReadCloser, error) {
	img, err := s.store.GetImage(ctx, id)
	if err != nil {
		return nil, nil, mapErr(err, "image")
	}
	img.NormalizeURL()
	f, err := os.Open(filepath.Join(uploadDir, img.Filename))
	if err != nil {
		return nil, nil, err
	}
	return img, f, nil
}

// sanitizeFilename strips path separators and traversal from a client filename.
func sanitizeFilename(name string) string {
	base := filepath.Base(name)
	base = strings.Map(func(r rune) rune {
		switch r {
		case '/', '\\', ':', '*', '?', '"', '<', '>', '|':
			return '_'
		}
		return r
	}, base)
	if base == "" || base == "." {
		return "image"
	}
	return base
}
