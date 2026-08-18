package httpapi

import (
	"net/http"
	"time"
)

// writeAttachment streams body as a file download with the given name.
func writeAttachment(w http.ResponseWriter, filename string, body []byte) {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

// nowRFC3339 returns the current UTC time in the canonical RFC3339 layout,
// used to stamp generated export filenames.
func nowRFC3339() string {
	return time.Now().UTC().Format("20060102T150405Z")
}
