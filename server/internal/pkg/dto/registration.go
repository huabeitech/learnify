package dto

type Registration struct {
	Email    string `json:"email"`
	Code     string `json:"code"`
	Ticket   string `json:"ticket"`
	Name     string `json:"name"`
	Password string `json:"password"`
}

type RegistrationProof struct {
	SameOrganization  bool   `json:"sameOrganization,omitempty"`
	Disabled          bool   `json:"disabled,omitempty"`
	Ticket            string `json:"ticket,omitempty"`
	Existing          bool   `json:"existing"`
	PendingActivation bool   `json:"pendingActivation"`
}
