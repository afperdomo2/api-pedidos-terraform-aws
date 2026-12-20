// Package config carga la configuración del servicio desde variables de entorno.
package config

import (
	"fmt"
	"os"
)

const (
	tableNameEnvVar    = "TABLE_NAME"
	environmentEnvVar  = "ENVIRONMENT"
	defaultEnvironment = "dev"
)

// Config contiene la configuración necesaria para ejecutar orders-api.
type Config struct {
	TableName   string
	Environment string
}

// Load lee las variables de entorno requeridas por la Lambda.
// ENVIRONMENT es opcional en dev y por defecto vale "dev".
func Load() (Config, error) {
	tableName := os.Getenv(tableNameEnvVar)
	if tableName == "" {
		return Config{}, fmt.Errorf("%s environment variable is required", tableNameEnvVar)
	}

	environment := os.Getenv(environmentEnvVar)
	if environment == "" {
		environment = defaultEnvironment
	}

	return Config{
		TableName:   tableName,
		Environment: environment,
	}, nil
}
