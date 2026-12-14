package services_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/rvxt21/queueing-system/internal/domain"
	"github.com/rvxt21/queueing-system/internal/service/services"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestListServices_ReturnsServicesFromRepository(t *testing.T) {
	t.Parallel()

	svc, m := service(t)

	want := []domain.Service{
		{ID: uuid.New(), ServiceCode: "passport_new", Name: "Apply for a new passport", Prefix: "PN", IsActive: true},
		{ID: uuid.New(), ServiceCode: "complaint", Name: "Complaint", Prefix: "CO", IsActive: false},
	}

	m.repo.EXPECT().GetServices(mock.Anything).Return(want, nil).Once()

	got, err := svc.ListServices(t.Context())

	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestListServices_ReturnsEmptyListWhenNoServices(t *testing.T) {
	t.Parallel()

	svc, m := service(t)

	m.repo.EXPECT().GetServices(mock.Anything).Return([]domain.Service{}, nil).Once()

	got, err := svc.ListServices(t.Context())

	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestListServices_WrapsRepositoryError(t *testing.T) {
	t.Parallel()

	svc, m := service(t)

	m.repo.EXPECT().GetServices(mock.Anything).Return(nil, errDB).Once()

	got, err := svc.ListServices(t.Context())

	require.ErrorIs(t, err, services.ErrListServices)
	require.ErrorIs(t, err, errDB)
	assert.Nil(t, got)
}
