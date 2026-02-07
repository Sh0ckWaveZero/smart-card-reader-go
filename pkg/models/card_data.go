package models

// SmartCardData represents the data read from a Thai national ID card
type SmartCardData struct {
	CitizenID        string `json:"citizenID"`
	TitleTH          string `json:"titleTH"`
	TitleEN          string `json:"titleEN"`
	FullNameTH       string `json:"fullNameTH"`
	FullNameEN       string `json:"fullNameEN"`
	FirstNameTH      string `json:"firstNameTH"`
	FirstNameEN      string `json:"firstNameEN"`
	LastNameTH       string `json:"lastNameTH"`
	LastNameEN       string `json:"lastNameEN"`
	DateOfBirth      string `json:"dateOfBirth"`
	Gender           string `json:"gender"` // "male" or "female"
	Religion         string `json:"religion"`
	CardIssuer       string `json:"cardIssuer"`
	IssueDate        string `json:"issueDate"`
	ExpireDate       string `json:"expireDate"` // Can be "ตลอดชีพ" for lifetime cards (age 70+)
	Address          string `json:"address"`
	PhotoAsBase64Uri string `json:"photoAsBase64Uri"`
}

// WebSocketMessage represents a message sent over WebSocket
type WebSocketMessage struct {
	Event string      `json:"event"`
	Data  interface{} `json:"data,omitempty"`
	Error string      `json:"error,omitempty"`
}

// Event types
const (
	EventCardInserted = "card-inserted"
	EventCardData     = "card-data"
	EventCardRemoved  = "card-removed"
	EventCardError    = "card-error"
	EventConnected    = "connected"
)
