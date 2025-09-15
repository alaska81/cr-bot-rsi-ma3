package webserver

type Responce struct {
	Success bool   `json:"success"`
	Return  any    `json:"return,omitempty"`
	Error   string `json:"error,omitempty"`
	Time    string `json:"time"`
}
