package dto

type ExternalLoginStartRequest struct {
	OrganizationCode string `json:"organizationCode"`
	Provider         string `json:"provider"`
	Entry            string `json:"entry"`
}

type ExternalLoginExchangeRequest struct {
	Code     string `json:"code"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ExternalLoginProviderRequest struct {
	Config  string `json:"config"`
	Enabled *bool  `json:"enabled"`
}

type ExternalLoginOption struct {
	Provider string `json:"provider"`
	Enabled  bool   `json:"enabled"`
	Config   any    `json:"config,omitempty"`
}
