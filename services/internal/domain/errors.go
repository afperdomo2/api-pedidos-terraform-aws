// Package domain define las entidades y reglas del negocio de pedidos.
package domain

import "errors"

// ErrOrderNotFound indica que el pedido solicitado no existe.
var ErrOrderNotFound = errors.New("order not found")

// ErrIdempotencyKeyAlreadyUsed indica que ya existe un registro vigente para la clave.
var ErrIdempotencyKeyAlreadyUsed = errors.New("idempotency key already used")

// ErrIdempotencyRecordNotFound indica que no se encontró el registro esperado de idempotencia.
var ErrIdempotencyRecordNotFound = errors.New("idempotency record not found")
