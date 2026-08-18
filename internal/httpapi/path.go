package httpapi

import (
	"net/http"
	"strconv"
)

// parseListParams extracts and validates the standard pagination query params
// shared by item lists, my-lists and claim lists. Invalid values fall back to
// defaults; page_size is capped at 100.
func parseListParams(r *http.Request) (page, pageSize int) {
	page, _ = strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	pageSize, _ = strconv.Atoi(r.URL.Query().Get("page_size"))
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}
