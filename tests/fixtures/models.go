package fixtures

import "fmt"

// ModelCatalog contains a single loopback gateway with two text-only models.
func ModelCatalog(url string) string {
	return fmt.Sprintf(`{"version":1,"providers":[{"id":"school","label":"校内网关","url":%q,"protocol":"chat-completions"}],
 "models":[{"id":"draft","providerId":"school","remoteModel":"edition-one","label":"轻量草拟","capability":"text","maxOutputTokens":1024},
 {"id":"long","providerId":"school","remoteModel":"edition-two","label":"长文本试用","capability":"text","maxOutputTokens":2048}]}`, url)
}
