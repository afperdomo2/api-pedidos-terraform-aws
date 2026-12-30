// Command outbox-publisher es la Lambda que publica en EventBridge los eventos PENDING del outbox.
package main

import (
	"context"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge"

	"orders-api/internal/config"
	"orders-api/internal/logging"
	"orders-api/internal/outbox/publisher"
)

func main() {
	cfg, err := config.LoadOutboxPublisher()
	if err != nil {
		logging.New("outbox-publisher", "unknown").Error("load config", "error", err)
		os.Exit(1)
	}

	logger := logging.New("outbox-publisher", cfg.Environment)

	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background())
	if err != nil {
		logger.Error("load aws config", "error", err)
		os.Exit(1)
	}

	outboxPublisher := publisher.NewPublisher(
		dynamodb.NewFromConfig(awsCfg),
		eventbridge.NewFromConfig(awsCfg),
		cfg.TableName,
		cfg.EventBusName,
		logger,
	)
	lambda.Start(outboxPublisher.Handle)
}
