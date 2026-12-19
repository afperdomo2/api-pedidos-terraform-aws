// Package repository encapsula el acceso a DynamoDB single-table.
package repository

import "github.com/aws/aws-sdk-go-v2/service/dynamodb"

// Repository es el repositorio de pedidos sobre DynamoDB.
// Los métodos concretos (crear/consultar pedido) se implementan en los siguientes puntos.
type Repository struct {
	client    *dynamodb.Client
	tableName string
}
