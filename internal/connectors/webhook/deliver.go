package webhook

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/campusos/CampusOS/internal/connectors/api"
	"github.com/campusos/CampusOS/internal/platform/outbound"
)

func (c *Catalog) Deliver(ctx context.Context, target api.Endpoint, v api.Publication) (int, error) {
	for _, r := range c.items {
		if r.endpoint != target {
			continue
		}
		data, err := json.Marshal(v)
		if err != nil {
			return 0, err
		}
		now := strconv.FormatInt(time.Now().Unix(), 10)
		id := v.DeliveryID.String()
		mac := hmac.New(sha256.New, []byte(r.key))
		mac.Write([]byte(now + "." + id + "."))
		mac.Write(data)
		headers := http.Header{}
		headers.Set("Content-Type", "application/json")
		headers.Set("X-CampusOS-Delivery", id)
		headers.Set("X-CampusOS-Timestamp", now)
		headers.Set("X-CampusOS-Signature", "v1="+hex.EncodeToString(mac.Sum(nil)))
		if r.endpoint.Idempotent {
			headers.Set("Idempotency-Key", id)
		}
		res, err := outbound.Post(ctx, r.endpoint.Destination, data, headers, 4096)
		if err != nil {
			return 0, err
		}
		if res.Status < 100 || res.Status > 599 {
			return 0, outbound.ErrUnknown
		}
		return res.Status, nil
	}
	return 0, ErrCatalog
}
