// Command orders-api es la Lambda que expone la API HTTP de pedidos.
package main

import (
	"context"
	"log"

	"github.com/aws/aws-lambda-go/lambda"

	"orders-api/internal/config"
	"orders-api/internal/httpapi"
	"orders-api/internal/repository"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	repo, err := repository.NewDynamoDBRepository(context.Background(), cfg.TableName)
	if err != nil {
		log.Fatalf("create repository: %v", err)
	}

	handler := httpapi.NewHandler(repo)
	lambda.Start(handler.Handle)
}
