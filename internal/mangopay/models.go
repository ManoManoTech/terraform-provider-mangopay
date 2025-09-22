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

type ApiError struct {
	Date    int    `json:"Date"`
	Id      string `json:"Id"`
	Message string `json:"Message"`
	Type    string `json:"Type"`
	Errors  map[string]any
}

type MangopayError interface {
	error
	Status() int
	ApiError() ApiError
}

type mangopayErrorImpl struct {
	status   int
	apiError ApiError
}

func (aerr ApiError) HookAlreadyRegistered() bool {
	if aerr.Type == "param_error" && aerr.Errors != nil && aerr.Errors["EventType"] != nil {
		if str, ok := aerr.Errors["EventType"].(string); ok {
			return str == "A hook has already been registered for this EventType"
		}
	}
	return false
}
