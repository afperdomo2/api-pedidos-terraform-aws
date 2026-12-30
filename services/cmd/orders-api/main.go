// Command orders-api es la Lambda que expone la API HTTP de pedidos.
package main

import (
	"context"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"orders-api/internal/config"
	"orders-api/internal/httpapi"
	"orders-api/internal/logging"
	"orders-api/internal/repository"
)

func main() {
	cfg, err := config.LoadOrdersAPI()
	if err != nil {
		logging.New("orders-api", "unknown").Error("load config", "error", err)
		os.Exit(1)
	}

	logger := logging.New("orders-api", cfg.Environment)

	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background())
	if err != nil {
		logger.Error("load aws config", "error", err)
		os.Exit(1)
	}

	repo := repository.NewRepository(dynamodb.NewFromConfig(awsCfg), cfg.TableName)
	handler := httpapi.NewHandler(repo, logger)
	lambda.Start(handler.Handle)
}
