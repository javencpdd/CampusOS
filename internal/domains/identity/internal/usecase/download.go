package usecase

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"io"
	"sync"
	"time"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
)

// No transaction spans a socket write. Bytes are checked after reading from
// disk and immediately before exposing them to the transport.
type guarded struct {
	file    io.ReadCloser
	check   func() error
	release func() error
	close   sync.Once
	err     error
}

func (g *guarded) Read(p []byte) (int, error) {
	n, err := g.file.Read(p[:min(len(p), 64<<10)])
	if n != 0 {
		if e := g.check(); e != nil {
			clear(p[:n])
			return 0, e
		}
	}
	return n, err
}
func (g *guarded) Close() error {
	g.close.Do(func() { g.err = errors.Join(g.file.Close(), g.release()) })
	return g.err
}

func (s Personal) ProtectDownload(ctx context.Context, a api.Actor, size int64, file io.ReadCloser, source func(context.Context) error) (io.ReadCloser, error) {
	if file == nil {
		return nil, api.ErrInvalid
	}
	if size <= 0 || source == nil || s.DB.InTransaction(ctx) {
		file.Close()
		return nil, api.ErrInvalid
	}
	id := uuid.New()
	var admitted bool
	err := s.DB.Within(ctx, func(tx context.Context) error {
		p, err := s.check(tx, a, false, api.FilesDownload)
		if err != nil {
			return err
		}
		if err = source(tx); err != nil {
			return err
		}
		admitted, err = s.Store.BeginDownload(tx, a, p, id, size)
		return err
	})
	if err != nil || !admitted {
		file.Close()
		if err == nil {
			err = api.ErrPersonalLimit
		}
		return nil, err
	}
	return &guarded{file: file, check: func() error {
		return s.DB.Within(ctx, func(tx context.Context) error {
			if err := s.Check(tx, a, api.FilesDownload); err != nil {
				return err
			}
			if err := s.Store.CheckDownload(tx, a, id); err != nil {
				return err
			}
			return source(tx)
		})
	}, release: func() error {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		return s.Store.EndDownload(cleanup, id)
	}}, nil
}
