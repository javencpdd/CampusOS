package mail

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/outbound"
)

type letter struct {
	ID        uuid.UUID `json:"id"`
	To        string    `json:"to"`
	Subject   string    `json:"subject"`
	Text      string    `json:"text"`
	ExpiresAt time.Time `json:"expiresAt"`
}

func (r *Relay) Send(ctx context.Context, v identity.Mail) (int, error) {
	msg := letter{ID: v.ID, To: v.Address, ExpiresAt: v.ExpiresAt.UTC()}
	switch v.Purpose {
	case identity.MailRegistration:
		msg.Subject = "CampusOS 注册邮箱验证"
	case "verify":
		msg.Subject = "CampusOS 找回邮箱验证"
	case "reset":
		msg.Subject = "CampusOS 普通账号密码重置"
	default:
		return 0, ErrSealed
	}
	msg.Text = msg.Subject + "\n\n" + v.Code + "\n\n请在 15 分钟内回到原站点粘贴完整验证码。请勿转发。如果这不是你的操作，请忽略此邮件。"
	body, err := json.Marshal(msg)
	if err != nil || r.aead == nil {
		return 0, ErrSealed
	}
	h := http.Header{}
	h.Set("Content-Type", "application/json")
	h.Set("Idempotency-Key", v.ID.String())
	h.Set("Authorization", "Bearer "+r.token)
	res, err := outbound.Post(ctx, r.url, body, h, 4096)
	if err != nil {
		return 0, err
	}
	return res.Status, nil
}
