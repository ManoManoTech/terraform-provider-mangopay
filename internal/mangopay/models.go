package mangopay

type AuthResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

type Hook struct {
	Id           string  `json:"Id,omitempty"`
	Url          string  `json:"Url"`
	Status       string  `json:"Status,omitempty"`
	Validity     string  `json:"Validity,omitempty"`
	EventType    string  `json:"EventType"`
	Tag          *string `json:"Tag,omitempty"`
	CreationDate int64   `json:"CreationDate,omitempty"`
}
