package api

// AdminPage is a distinct projection. Web moderators never receive a
// reference or the installation identity.
type AdminPage struct {
	Page
	HintRef string `json:"hintRef,omitempty"`
}

type HintRequest struct {
	Reference string `json:"reference"`
}
type Hint struct {
	Version
	Hint string `json:"hint"`
}
type Hints struct {
	Items      []Hint `json:"items"`
	ValidForMs int64  `json:"validForMs"`
}
