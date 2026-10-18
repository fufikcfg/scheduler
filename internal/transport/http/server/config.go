package server

type APIConfig struct {
	MaxLimit int
}

func NewAPIConfig(maxLimit int) APIConfig {
	if maxLimit < 0 {
		maxLimit = 0
	}
	return APIConfig{MaxLimit: maxLimit}
}
