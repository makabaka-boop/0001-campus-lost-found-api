package httpapi

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
)

// uploadImageReq performs a multipart image upload against the given handler.
func uploadImageReq(t *testing.T, h http.Handler, itemID int64, filename string, data []byte, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile("image", filename)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := fw.Write(data); err != nil {
		t.Fatalf("write image data: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}

	path := "/api/v1/items/" + itoa(itemID) + "/images"
	req := httptest.NewRequest(http.MethodPost, path, &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

// TestImageURLPersisted verifies that the relative url returned from the upload
// endpoint is persisted and echoed back by the list endpoint.
func TestImageURLPersisted(t *testing.T) {
	api, _ := newTestAPI(t)
	h := api.Router()

	createBody := `{"item_type":"FOUND","title":"书包","category":"书包","location":"操场","contact_name":"张三","contact_type":"PHONE","contact_value":"13800138000"}`
	rr := doReq(t, h, http.MethodPost, "/api/v1/items", createBody, map[string]string{"X-User-Id": "p1"})
	if rr.Code != http.StatusCreated {
		t.Fatalf("create = %d %s", rr.Code, rr.Body.String())
	}
	var created struct {
		Item struct {
			ID int64 `json:"id"`
		} `json:"item"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal create: %v", err)
	}
	itemID := created.Item.ID

	// Upload an image and confirm the response carries a relative url.
	rr = uploadImageReq(t, h, itemID, "photo.png", []byte("fake-image-bytes"), map[string]string{"X-User-Id": "p1"})
	if rr.Code != http.StatusCreated {
		t.Fatalf("upload = %d %s", rr.Code, rr.Body.String())
	}
	var uploaded struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &uploaded); err != nil {
		t.Fatalf("unmarshal upload: %v", err)
	}
	if uploaded.URL == "" {
		t.Fatalf("upload response should contain a non-empty url, got %q", uploaded.URL)
	}

	// List images for the same item: each url must match the uploaded url.
	rr = doReq(t, h, http.MethodGet, "/api/v1/items/"+itoa(itemID)+"/images", "", nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("list = %d %s", rr.Code, rr.Body.String())
	}
	var listed struct {
		Images []struct {
			URL string `json:"url"`
		} `json:"images"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &listed); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	if len(listed.Images) != 1 {
		t.Fatalf("expected 1 image in list, got %d: %s", len(listed.Images), rr.Body.String())
	}
	if listed.Images[0].URL != uploaded.URL {
		t.Fatalf("list url %q does not match uploaded url %q; url was not persisted", listed.Images[0].URL, uploaded.URL)
	}
}
