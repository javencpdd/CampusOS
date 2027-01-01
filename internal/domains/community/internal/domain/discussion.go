package domain

import (
	"strings"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community/api"
)

func NormalizeReply(in api.ReplyInput) (api.ReplyInput, error) {
	in.Body = strings.TrimSpace(in.Body)
	if in.CommandID == uuid.Nil || in.ThreadRevision < 1 || !validText(in.Body, 5000) {
		return api.ReplyInput{}, api.ErrInvalid
	}
	return in, nil
}

func CheckLike(in api.LikeInput) error {
	if in.CommandID == uuid.Nil || in.TargetID == uuid.Nil || in.TargetRevision < 1 ||
		(in.TargetKind != "thread" && in.TargetKind != "reply") || in.ExpectedRevision < 0 || (!in.Active && in.ExpectedRevision == 0) {
		return api.ErrInvalid
	}
	return nil
}

type ReplyRow struct {
	Reply    api.Reply
	AuthorID uuid.UUID
}
