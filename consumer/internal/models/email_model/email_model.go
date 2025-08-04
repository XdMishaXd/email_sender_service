package emailmodel

type EmailMessage struct {
	Email       string `json:"to"`
	Name        string `json:"from"`
	MessageText string `json:"message"`
	Subject     string `json:"subject"`
}
