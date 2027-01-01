package api

import (
	"context"
	"io"
)

// ProtectDownload takes ownership of the file even on failure. The supplied
// check runs in a short transaction before sending any chunk of content.
type PersonalDownloads interface {
	PersonalChecker
	ProtectDownload(context.Context, Actor, int64, io.ReadCloser, func(context.Context) error) (io.ReadCloser, error)
}
