package snapshot

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"

	"github.com/campusos/CampusOS/internal/platform/config"
)

var reference = regexp.MustCompile("^CAMPUSOS_((MODEL_TOKEN|MACHINE_TOKEN|WEBHOOK_KEY|MAIL_TOKEN|MAIL_SEAL)_[A-Z0-9_]{1,48}|ADMIN_EXTENSION_KEYS/[a-z][a-z0-9-]{0,47})$")

// Record operator references, never their resolved values, user data, model
// endpoints, or database connection strings. Disabled integrations need none.
func references(cfg config.Config) ([]string, error) {
	type entry struct {
		Credential string `json:"credential"`
		Key        string `json:"key"`
	}
	keys := []string{}
	for _, source := range []struct{ catalog, prefix string }{
		{cfg.ModelCatalog, "MODEL_TOKEN_"}, {cfg.MachineCatalog, "MACHINE_TOKEN_"}, {cfg.WebhookCatalog, "WEBHOOK_KEY_"},
	} {
		if source.catalog == "" {
			continue
		}
		var items []entry
		if source.prefix == "MODEL_TOKEN_" {
			var config struct {
				Providers []entry `json:"providers"`
			}
			if json.Unmarshal([]byte(source.catalog), &config) != nil {
				return nil, ErrInvalid
			}
			items = config.Providers
		} else if json.Unmarshal([]byte(source.catalog), &items) != nil {
			return nil, ErrInvalid
		}
		for _, item := range items {
			if item.Credential != "" {
				keys = append(keys, "CAMPUSOS_"+source.prefix+item.Credential)
			}
		}
	}
	if cfg.MailRelay != "" {
		var relay entry
		if json.Unmarshal([]byte(cfg.MailRelay), &relay) != nil {
			return nil, ErrInvalid
		}
		keys = append(keys, "CAMPUSOS_MAIL_TOKEN_"+relay.Credential, "CAMPUSOS_MAIL_SEAL_"+relay.Key)
	}
	if cfg.AdminExtensionKeys != "" {
		for _, raw := range strings.Split(cfg.AdminExtensionKeys, ",") {
			name, _, ok := strings.Cut(strings.TrimSpace(raw), "=")
			if !ok {
				return nil, ErrInvalid
			}
			keys = append(keys, "CAMPUSOS_ADMIN_EXTENSION_KEYS/"+name)
		}
	}
	slices.Sort(keys)
	return slices.Compact(keys), nil
}
