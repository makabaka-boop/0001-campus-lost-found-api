package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"campus-lost-found/internal/service"
	"campus-lost-found/internal/store"
)

func newTestAPI(t *testing.T) (*API, *store.DB) {
	t.Helper()
	db, err := store.New(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return New(service.New(db)), db
}

func doReq(t *testing.T, h http.Handler, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var rdr *bytes.Reader
	if body != "" {
		rdr = bytes.NewReader([]byte(body))
	} else {
		rdr = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, rdr)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func TestHealth(t *testing.T) {
	api, _ := newTestAPI(t)
	rr := doReq(t, api.Router(), http.MethodGet, "/healthz", "", nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("health status = %d", rr.Code)
	}
	var body map[string]string
	json.Unmarshal(rr.Body.Bytes(), &body)
	if body["status"] != "ok" {
		t.Fatalf("health body = %v", body)
	}
}

func TestCreateItemValidation400(t *testing.T) {
	api, _ := newTestAPI(t)
	rr := doReq(t, api.Router(), http.MethodPost, "/api/v1/items",
		`{"item_type":"LOST","category":"手机"}`, map[string]string{"X-User-Id": "u1"})
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestFullFlow(t *testing.T) {
	api, _ := newTestAPI(t)
	h := api.Router()
	admin := map[string]string{"X-User-Id": "admin1", "X-User-Role": "admin"}

	// create found item
	createBody := `{"item_type":"FOUND","title":"黑色钱包","category":"钱包","location":"图书馆","contact_name":"拾到者","contact_type":"PHONE","contact_value":"13800138000","description":"在图书馆拾到"}`
	rr := doReq(t, h, http.MethodPost, "/api/v1/items", createBody, map[string]string{"X-User-Id": "p1"})
	if rr.Code != http.StatusCreated {
		t.Fatalf("create = %d %s", rr.Code, rr.Body.String())
	}
	var created struct {
		Item struct {
			ID int64 `json:"id"`
		} `json:"item"`
	}
	json.Unmarshal(rr.Body.Bytes(), &created)
	itemID := created.Item.ID

	// list filter by category
	rr = doReq(t, h, http.MethodGet, "/api/v1/items?category=钱包&page=1&page_size=10", "", nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("list = %d", rr.Code)
	}
	var list struct {
		Total int64 `json:"total"`
	}
	json.Unmarshal(rr.Body.Bytes(), &list)
	if list.Total != 1 {
		t.Fatalf("expected total 1, got %d", list.Total)
	}

	// submit claim
	claimBody := `{"applicant_name":"失主","contact_type":"PHONE","contact_value":"13900139000","feature_desc":"内有身份证"}`
	claimPath := "/api/v1/items/" + itoa(itemID) + "/claims"
	rr = doReq(t, h, http.MethodPost, claimPath, claimBody, map[string]string{"X-User-Id": "cl1"})
	if rr.Code != http.StatusCreated {
		t.Fatalf("claim = %d %s", rr.Code, rr.Body.String())
	}
	var claim struct {
		ID int64 `json:"id"`
	}
	json.Unmarshal(rr.Body.Bytes(), &claim)

	// admin approve
	reviewBody := `{"action":"approve","note":"确认无误"}`
	rr = doReq(t, h, http.MethodPost, "/api/v1/claims/"+itoa(claim.ID)+"/review", reviewBody, admin)
	if rr.Code != http.StatusOK {
		t.Fatalf("review = %d %s", rr.Code, rr.Body.String())
	}
	var review struct {
		Item struct {
			Status string `json:"status"`
		} `json:"item"`
	}
	json.Unmarshal(rr.Body.Bytes(), &review)
	if review.Item.Status != "CLAIMED" {
		t.Fatalf("expected claimed, got %s", review.Item.Status)
	}

	// changelogs
	rr = doReq(t, h, http.MethodGet, "/api/v1/items/"+itoa(itemID)+"/changelogs", "", admin)
	if rr.Code != http.StatusOK {
		t.Fatalf("changelogs = %d", rr.Code)
	}
	var logs struct {
		Changelogs []struct {
			Operation string `json:"operation"`
		} `json:"changelogs"`
	}
	json.Unmarshal(rr.Body.Bytes(), &logs)
	if len(logs.Changelogs) < 2 {
		t.Fatalf("expected at least 2 changelogs, got %d", len(logs.Changelogs))
	}
}

func TestContactMasking(t *testing.T) {
	api, _ := newTestAPI(t)
	h := api.Router()
	createBody := `{"item_type":"FOUND","title":"手机","category":"手机","location":"教学楼","contact_name":"张三","contact_type":"PHONE","contact_value":"13800138000"}`
	rr := doReq(t, h, http.MethodPost, "/api/v1/items", createBody, map[string]string{"X-User-Id": "p1"})
	var created struct {
		Item struct {
			ID int64 `json:"id"`
		} `json:"item"`
	}
	json.Unmarshal(rr.Body.Bytes(), &created)

	rr = doReq(t, h, http.MethodGet, "/api/v1/items/"+itoa(created.Item.ID), "", map[string]string{"X-User-Id": "u2"})
	var it struct {
		ContactValue string `json:"contact_value"`
	}
	json.Unmarshal(rr.Body.Bytes(), &it)
	if !strings.Contains(it.ContactValue, "****") {
		t.Fatalf("expected masked contact, got %s", it.ContactValue)
	}
}

func itoa(n int64) string {
	return strconv.FormatInt(n, 10)
}
