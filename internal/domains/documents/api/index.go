package api

import (
	"errors"
	"time"
)

// IndexText returns only the exact edition selected by the owner. No
// storage key, file name or historical version crosses this interface.
type IndexText struct {
	Title string
	Body  string
	Time  time.Time
}

const TextLimit = 256 << 10

var ErrTextUnavailable = errors.New("document not eligible for text search")
