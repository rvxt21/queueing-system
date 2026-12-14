package services_test

import (
	"errors"
	"testing"

	"github.com/rvxt21/queueing-system/internal/service/services"
	"github.com/rvxt21/queueing-system/test/mocks"
)

var errDB = errors.New("connection refused")

type MockServices struct {
	repo *mocks.ServicesRepository
}

func service(t *testing.T) (*services.Service, *MockServices) {
	t.Helper()

	repo := mocks.NewServicesRepository(t)

	return services.NewService(repo), &MockServices{repo: repo}
}
