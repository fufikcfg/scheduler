package ctxkey

type contextKey string

const (
	Logger contextKey = "logger"

	AppCfgKey contextKey = "appCfgKey"
)
