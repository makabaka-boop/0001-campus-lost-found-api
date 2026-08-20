package model

import (
	"strconv"
	"time"
)

// Image is metadata for an uploaded item image stored on disk.
type Image struct {
	ID        int64     `json:"id"`
	ItemID    int64     `json:"item_id"`
	Filename  string    `json:"filename"`
	URL       string    `json:"url"`
	Bytes     int64     `json:"bytes"`
	CreatedAt time.Time `json:"created_at"`
}

// ImageURLPrefix is the public API path used to retrieve stored images.
const ImageURLPrefix = "/api/v1/images/"

// NewImage builds image metadata before the persistence layer assigns its ID.
func NewImage(itemID int64, filename string, bytes int64, createdAt time.Time) *Image {
	return &Image{
		ItemID:    itemID,
		Filename:  filename,
		Bytes:     bytes,
		CreatedAt: createdAt,
	}
}

// ImageURL returns the stable public path for a persisted image.
func ImageURL(id int64) string {
	if id < 1 {
		return ""
	}
	return ImageURLPrefix + strconv.FormatInt(id, 10)
}

// AssignID applies the database identity and its dependent public URL together.
func (img *Image) AssignID(id int64) {
	img.ID = id
	img.URL = ImageURL(id)
}

// NormalizeURL restores the canonical URL when metadata came from persistence.
func (img *Image) NormalizeURL() {
	img.URL = ImageURL(img.ID)
}

// NormalizeImageURLs applies the public URL contract to a list response.
func NormalizeImageURLs(images []Image) {
	for i := range images {
		images[i].NormalizeURL()
	}
}
