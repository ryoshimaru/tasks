package model

type ErrorDetails struct {
	Field   string `json:"field"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Error struct {
		Code    string         `json:"code"`
		Message string         `json:"message"`
		Details []ErrorDetails `json:"details"`
	} `json:"error"`
	RequestID string `json:"requestId"`
}
