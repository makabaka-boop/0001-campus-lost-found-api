package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"campus-lost-found/internal/service"
)

// TestUploadImageHonorsRequestContext verifies that the upload handler passes
// the request context (instead of context.Background()) down to SaveImage. A
// request whose context is already canceled must not result in a 201 Created;
// the upload must be aborted.
func TestUploadImageHonorsRequestContext(t *testing.T) {
	api, _ := newTestAPI(t)
	service.SetUploadDir(filepath.Join(t.TempDir(), "uploads"))

	// Prepare an item to upload against.
	h := api.Router()
	createBody := `{"item_type":"FOUND","title":"手机","category":"手机","location":"教室","contact_name":"王五","contact_type":"PHONE","contact_value":"13800138000"}`
	rr := doReq(t, h, http.MethodPost, "/api/v1/items", createBody, map[string]string{"X-User-Id": "p1"})
	if rr.Code != http.StatusCreated {
		t.Fatalf("create = %d %s", rr.Code, rr.Body.String())
	}
	var created struct {
		Item struct {
			ID int64 `json:"id"`
		} `json:"item"`
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &created)

	// Build a multipart upload request whose context is already canceled.
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("image", "photo.png")
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := fw.Write([]byte("fake-image-bytes")); err != nil {
		t.Fatalf("write image: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/items/"+itoa(created.Item.ID)+"/images", &buf)
	req = req.WithContext(ctx)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("X-User-Id", "p1")

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code == http.StatusCreated {
		t.Fatalf("expected upload to be aborted with a canceled request context, got 201 Created")
	}
}
