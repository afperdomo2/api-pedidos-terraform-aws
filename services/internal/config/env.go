// Package config carga la configuración de las Lambdas desde variables de entorno.
package config

import (
	"fmt"
	"os"
)

const (
	tableNameEnvVar    = "TABLE_NAME"
	eventBusNameEnvVar = "EVENT_BUS_NAME"
	environmentEnvVar  = "ENVIRONMENT"
	defaultEnvironment = "dev"
)

// requiredEnv lee una variable de entorno obligatoria y falla si está vacía.
func requiredEnv(name string) (string, error) {
	value := os.Getenv(name)
	if value == "" {
		return "", fmt.Errorf("%s environment variable is required", name)
	}
	return value, nil
}

// environment devuelve ENVIRONMENT o el valor por defecto si no está definida.
func environment(fallback string) string {
	value := os.Getenv(environmentEnvVar)
	if value == "" {
		return fallback
	}
	return value
}
