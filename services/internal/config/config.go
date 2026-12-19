// Package config carga la configuración del servicio desde variables de entorno.
package config

import (
	"fmt"
	"os"
)

const tableNameEnvVar = "TABLE_NAME"

// Config contiene la configuración necesaria para ejecutar orders-api.
type Config struct {
	TableName string
}

// Load lee las variables de entorno requeridas por la Lambda.
func Load() (Config, error) {
	tableName := os.Getenv(tableNameEnvVar)
	if tableName == "" {
		return Config{}, fmt.Errorf("%s environment variable is required", tableNameEnvVar)
	}

	return Config{TableName: tableName}, nil
}
