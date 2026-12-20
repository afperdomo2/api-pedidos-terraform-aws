// Command orders-api es la Lambda que expone la API HTTP de pedidos.
package main

import (
	"context"
	"os"

	"github.com/aws/aws-lambda-go/lambda"

	"orders-api/internal/config"
	"orders-api/internal/httpapi"
	"orders-api/internal/logging"
	"orders-api/internal/repository"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		logging.New("orders-api", "unknown").Error("load config", "error", err)
		os.Exit(1)
	}

	logger := logging.New("orders-api", cfg.Environment)

	repo, err := repository.NewDynamoDBRepository(context.Background(), cfg.TableName)
	if err != nil {
		logger.Error("create repository", "error", err)
		os.Exit(1)
	}

	handler := httpapi.NewHandler(repo, logger)
	lambda.Start(handler.Handle)
}
