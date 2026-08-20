package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestUploadThenListImages verifies the image URL survives a subsequent list.
func TestUploadThenListImages(t *testing.T) {
	api, _ := newTestAPI(t)
	h := api.Router()

	createBody := `{"item_type":"FOUND","title":"雨伞","category":"雨伞","location":"食堂","contact_name":"张三","contact_type":"PHONE","contact_value":"13800138000"}`
	rr := doReq(t, h, http.MethodPost, "/api/v1/items", createBody, map[string]string{"X-User-Id": "u-mine"})
	if rr.Code != http.StatusCreated {
		t.Fatalf("create = %d", rr.Code)
	}
	var created struct {
		Item struct {
			ID int64 `json:"id"`
		} `json:"item"`
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &created)

	// multipart upload
	body := "--boundary\r\nContent-Disposition: form-data; name=\"image\"; filename=\"pic.jpg\"\r\nContent-Type: image/jpeg\r\n\r\nfakebytes\r\n--boundary--\r\n"
	req := httptest.NewRequest(http.MethodPost, "/api/v1/items/"+itoa(created.Item.ID)+"/images", strings.NewReader(body))
	req.Header.Set("Content-Type", "multipart/form-data; boundary=boundary")
	req.Header.Set("X-User-Id", "u-mine")
	up := httptest.NewRecorder()
	h.ServeHTTP(up, req)
	if up.Code != http.StatusCreated {
		t.Fatalf("upload = %d %s", up.Code, up.Body.String())
	}
	var uploaded struct {
		URL string `json:"url"`
	}
	_ = json.Unmarshal(up.Body.Bytes(), &uploaded)
	if uploaded.URL == "" {
		t.Fatal("upload response url is empty")
	}

	rr = doReq(t, h, http.MethodGet, "/api/v1/items/"+itoa(created.Item.ID)+"/images", "", nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("list = %d %s", rr.Code, rr.Body.String())
	}
	var listing struct {
		Images []struct {
			URL string `json:"url"`
		} `json:"images"`
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &listing)
	if len(listing.Images) != 1 {
		t.Fatalf("expected 1 image, got %d: %s", len(listing.Images), rr.Body.String())
	}
	if listing.Images[0].URL == "" {
		t.Fatalf("list image url is empty (upload returned %q)", uploaded.URL)
	}
}

// TestMyLists verifies a publisher can list their own items and claims.
func TestMyLists(t *testing.T) {
	api, _ := newTestAPI(t)
	h := api.Router()

	createBody := `{"item_type":"FOUND","title":"雨伞","category":"雨伞","location":"食堂","contact_name":"张三","contact_type":"PHONE","contact_value":"13800138000"}`
	rr := doReq(t, h, http.MethodPost, "/api/v1/items", createBody, map[string]string{"X-User-Id": "u-mine"})
	if rr.Code != http.StatusCreated {
		t.Fatalf("create = %d", rr.Code)
	}

	rr = doReq(t, h, http.MethodGet, "/api/v1/my/items?page=1&page_size=10", "", map[string]string{"X-User-Id": "u-mine"})
	if rr.Code != http.StatusOK {
		t.Fatalf("my items = %d %s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), `"title":"雨伞"`) {
		t.Fatalf("expected own item in my items: %s", rr.Body.String())
	}

	// anonymous access to my-items must be rejected
	rr = doReq(t, h, http.MethodGet, "/api/v1/my/items", "", nil)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for anonymous my-items, got %d", rr.Code)
	}
}

// TestDashboardStats verifies the admin-only aggregation endpoint.
func TestDashboardStats(t *testing.T) {
	api, _ := newTestAPI(t)
	h := api.Router()

	createBody := `{"item_type":"LOST","title":"钥匙","category":"钥匙","location":"宿舍","contact_name":"李四","contact_type":"PHONE","contact_value":"13800138000"}`
	rr := doReq(t, h, http.MethodPost, "/api/v1/items", createBody, map[string]string{"X-User-Id": "p1"})
	if rr.Code != http.StatusCreated {
		t.Fatalf("create = %d", rr.Code)
	}

	admin := map[string]string{"X-User-Id": "a1", "X-User-Role": "admin"}
	rr = doReq(t, h, http.MethodGet, "/api/v1/admin/stats", "", admin)
	if rr.Code != http.StatusOK {
		t.Fatalf("stats = %d %s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), `"total_items":1`) {
		t.Fatalf("expected total_items 1: %s", rr.Body.String())
	}

	// non-admin must be forbidden
	rr = doReq(t, h, http.MethodGet, "/api/v1/admin/stats", "", map[string]string{"X-User-Id": "u1"})
	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin stats, got %d", rr.Code)
	}
}

// TestRegisterLogin verifies account creation and token issuance.
func TestRegisterLogin(t *testing.T) {
	api, _ := newTestAPI(t)
	h := api.Router()

	reg := `{"username":"alice01","password":"secret123","display_name":"Alice"}`
	rr := doReq(t, h, http.MethodPost, "/api/v1/register", reg, nil)
	if rr.Code != http.StatusCreated {
		t.Fatalf("register = %d %s", rr.Code, rr.Body.String())
	}

	// duplicate username
	rr = doReq(t, h, http.MethodPost, "/api/v1/register", reg, nil)
	if rr.Code != http.StatusConflict {
		t.Fatalf("expected 409 duplicate, got %d", rr.Code)
	}

	// login with correct password
	login := `{"username":"alice01","password":"secret123"}`
	rr = doReq(t, h, http.MethodPost, "/api/v1/login", login, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("login = %d %s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), `"token":"`) {
		t.Fatalf("expected token in login response: %s", rr.Body.String())
	}

	// login with wrong password
	bad := `{"username":"alice01","password":"wrongpass"}`
	rr = doReq(t, h, http.MethodPost, "/api/v1/login", bad, nil)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 wrong password, got %d", rr.Code)
	}
}

// TestExportChangelogsCSV verifies the CSV attachment endpoint.
func TestExportChangelogsCSV(t *testing.T) {
	api, _ := newTestAPI(t)
	h := api.Router()

	createBody := `{"item_type":"FOUND","title":"手机","category":"手机","location":"教室","contact_name":"王五","contact_type":"PHONE","contact_value":"13800138000"}`
	rr := doReq(t, h, http.MethodPost, "/api/v1/items", createBody, map[string]string{"X-User-Id": "p1"})
	if rr.Code != http.StatusCreated {
		t.Fatalf("create = %d", rr.Code)
	}
	var created struct {
		Item struct {
			ID int64 `json:"id"`
		} `json:"item"`
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &created)

	rr = doReq(t, h, http.MethodGet, "/api/v1/items/"+itoa(created.Item.ID)+"/changelogs/export", "", nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("export = %d", rr.Code)
	}
	if !strings.Contains(rr.Header().Get("Content-Type"), "text/csv") {
		t.Fatalf("expected csv content type, got %q", rr.Header().Get("Content-Type"))
	}
	if !strings.Contains(rr.Body.String(), "operation") {
		t.Fatalf("expected csv header row: %s", rr.Body.String())
	}
}
