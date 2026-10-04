package apputil

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type InstanceAppName struct {
	Name string `envconfig:"KEY"`
}

func (c InstanceAppName) GetInstanceAppName() (string, error) {
	var instanceName InstanceAppName

	if err := envconfig.Process("APP", &instanceName); err != nil {
		return "", fmt.Errorf("err get app var: %w", err)
	}
	c.Name = instanceName.Name

	if len(c.Name) < 6 {
		return c.Name, nil
	}
	return c.Name[:6], nil
}
