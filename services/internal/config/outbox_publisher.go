package config

// OutboxPublisherConfig contiene la configuración de outbox-publisher.
type OutboxPublisherConfig struct {
	TableName    string
	EventBusName string
	Environment  string
}

// LoadOutboxPublisher lee las variables de entorno requeridas por outbox-publisher.
// ENVIRONMENT es opcional en dev y por defecto vale "dev".
func LoadOutboxPublisher() (OutboxPublisherConfig, error) {
	tableName, err := requiredEnv(tableNameEnvVar)
	if err != nil {
		return OutboxPublisherConfig{}, err
	}
	eventBusName, err := requiredEnv(eventBusNameEnvVar)
	if err != nil {
		return OutboxPublisherConfig{}, err
	}

	return OutboxPublisherConfig{
		TableName:    tableName,
		EventBusName: eventBusName,
		Environment:  environment(defaultEnvironment),
	}, nil
}
