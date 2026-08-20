package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
)

// notFoundCases lists "look up a record by id" routes where a missing id must
// produce 404 NOT_FOUND rather than 500.
type nfCase struct {
	name    string
	method  string
	path    string
	body    string
	headers map[string]string
}

func TestNotFoundByIDReturns404(t *testing.T) {
	api, _ := newTestAPI(t)
	h := api.Router()
	admin := map[string]string{"X-User-Id": "admin1", "X-User-Role": "admin"}

	cases := []nfCase{
		{name: "get item", method: http.MethodGet, path: "/api/v1/items/999999", headers: nil},
		{name: "get image", method: http.MethodGet, path: "/api/v1/images/999999", headers: nil},
		{name: "list images", method: http.MethodGet, path: "/api/v1/items/999999/images", headers: nil},
		{name: "list changelogs", method: http.MethodGet, path: "/api/v1/items/999999/changelogs", headers: nil},
		{name: "export changelogs", method: http.MethodGet, path: "/api/v1/items/999999/changelogs/export", headers: nil},
		{name: "list claims", method: http.MethodGet, path: "/api/v1/items/999999/claims", headers: admin},
		{name: "review claim", method: http.MethodPost, path: "/api/v1/claims/999999/review", body: `{"action":"approve","note":"x"}`, headers: admin},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rr := doReq(t, h, tc.method, tc.path, tc.body, tc.headers)
			if rr.Code != http.StatusNotFound {
				t.Fatalf("%s: expected 404, got %d (body=%s)", tc.name, rr.Code, rr.Body.String())
			}
			var body struct {
				Code string `json:"code"`
			}
			_ = json.Unmarshal(rr.Body.Bytes(), &body)
			if body.Code != "NOT_FOUND" {
				t.Fatalf("%s: expected code NOT_FOUND, got %q", tc.name, body.Code)
			}
		})
	}
}
