// Package outbox contiene los tipos y estados de publicación del outbox.
package outbox

// OutboxStatus representa el estado de publicación de un evento.
type OutboxStatus string

const (
	// OutboxStatusPending indica que el evento todavía debe publicarse.
	OutboxStatusPending OutboxStatus = "PENDING"
	// OutboxStatusPublished indica que EventBridge aceptó el evento.
	OutboxStatusPublished OutboxStatus = "PUBLISHED"
)

// IsValid indica si el estado pertenece al ciclo de publicación definido.
func (s OutboxStatus) IsValid() bool {
	switch s {
	case OutboxStatusPending, OutboxStatusPublished:
		return true
	default:
		return false
	}
}
