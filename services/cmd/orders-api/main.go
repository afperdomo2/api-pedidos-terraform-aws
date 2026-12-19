// Command orders-api es la Lambda que expone la API HTTP de pedidos.
package main

import (
	"github.com/aws/aws-lambda-go/lambda"
)

func main() {
	lambda.Start(handler)
}

// handler es un placeholder: en los siguientes puntos de la Fase 1 se implementa
// el handler real para API Gateway HTTP API (payload v2.0).
func handler() error {
	return nil
}
