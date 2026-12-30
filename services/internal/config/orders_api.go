package config

// OrdersAPIConfig contiene la configuración necesaria para ejecutar orders-api.
type OrdersAPIConfig struct {
	TableName   string
	Environment string
}

// LoadOrdersAPI lee las variables de entorno requeridas por orders-api.
// ENVIRONMENT es opcional en dev y por defecto vale "dev".
func LoadOrdersAPI() (OrdersAPIConfig, error) {
	tableName, err := requiredEnv(tableNameEnvVar)
	if err != nil {
		return OrdersAPIConfig{}, err
	}

	return OrdersAPIConfig{
		TableName:   tableName,
		Environment: environment(defaultEnvironment),
	}, nil
}
