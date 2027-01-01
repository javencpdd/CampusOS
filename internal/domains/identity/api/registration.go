package api

// The public registration command never accepts a role or account kind.
type SignUp struct {
	Login       string `json:"login"`
	DisplayName string `json:"displayName"`
	Password    string `json:"password"`
}

type Registration struct {
	Recovery bool `json:"recovery"`
	Open     bool `json:"open"`
}
