package apputil

type InstanceAppName struct {
	Name string `envconfig:"APP_KEY" required:"true"`
}

func (c InstanceAppName) GetInstanceAppName() string {
	if len(c.Name) < 6 {
		return c.Name
	}
	return c.Name[:6]
}
