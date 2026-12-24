package models

// this struct is local application api's simple json error response.
type ErrorReply struct {
	Error string `json:"error"`
}
