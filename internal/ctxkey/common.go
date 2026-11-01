package ctxkey

type contextKey string

const (
	Logger    contextKey = "logger"
	RequestID contextKey = "request_id"
)
