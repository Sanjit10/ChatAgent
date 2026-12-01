package channels

import "github.com/Sanjit10/ChatAgent/server/internal/shared/store"

type PostgresStore struct {
	*store.Queries
}

func NewPostgresStore(queries *store.Queries) *PostgresStore {
	return &PostgresStore{Queries: queries}
}
