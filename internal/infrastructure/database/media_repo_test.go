package database

import (
	"testing"

	"github.com/venslupro/todo-api/internal/app/service"
)

func TestPostgresMediaRepository_NewPostgresMediaRepository(t *testing.T) {
	repo := NewPostgresMediaRepository(nil)
	if repo == nil {
		t.Fatal("expected non-nil repository")
	}
}

func TestPostgresMediaRepository_InterfaceCompliance(t *testing.T) {
	var _ service.MediaRepository = (*PostgresMediaRepository)(nil)
}
