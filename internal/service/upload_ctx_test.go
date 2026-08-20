package service

import (
	"context"
	"path/filepath"
	"testing"

	"campus-lost-found/internal/model"
)

// TestSaveImageHonorsContext verifies that a canceled request context is
// propagated through item lookup and image metadata insertion. When the
// context is already canceled, SaveImage must abort instead of silently
// continuing with context.Background() underneath.
func TestSaveImageHonorsContext(t *testing.T) {
	svc, _ := newTestService(t)
	SetUploadDir(filepath.Join(t.TempDir(), "uploads"))

	ctx := context.Background()
	it, _, err := svc.CreateItem(ctx, validItemInput(), model.Actor{ID: "p1", Name: "张三", Role: model.RoleUser})
	if err != nil {
		t.Fatalf("create item: %v", err)
	}

	canceled, cancel := context.WithCancel(ctx)
	cancel()

	if _, err := svc.SaveImage(canceled, it.ID, "photo.png", []byte("fake-image-bytes")); err == nil {
		t.Fatal("expected SaveImage to fail when the context is canceled, but it succeeded")
	}
}
