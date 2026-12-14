package services_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/rvxt21/queueing-system/internal/domain"
	"github.com/rvxt21/queueing-system/internal/service/services"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type createFn = func(service *domain.Service, counter *domain.TicketCounter) (*domain.Ticket, error)

func callCreateFn(service *domain.Service, counter *domain.TicketCounter) func(context.Context, string, createFn) (*domain.Ticket, error) {
	return func(_ context.Context, _ string, fn createFn) (*domain.Ticket, error) {
		ticket, err := fn(service, counter)
		if err != nil {
			return nil, err
		}

		ticket.ID = uuid.New()
		ticket.Status = domain.TicketStatusNew

		return ticket, nil
	}
}

func TestRequestService_CreatesTicketWithNextNumber(t *testing.T) {
	t.Parallel()

	svc, m := service(t)

	passport := &domain.Service{ServiceCode: "passport_new", Prefix: "PN", IsActive: true}
	counter := &domain.TicketCounter{ServiceCode: "passport_new", LastNumber: 41}

	m.repo.EXPECT().
		CreateTicket(mock.Anything, "passport_new", mock.Anything).
		RunAndReturn(callCreateFn(passport, counter)).
		Once()

	ticket, err := svc.RequestService(t.Context(), "passport_new")

	require.NoError(t, err)
	require.NotNil(t, ticket)
	assert.NotZero(t, ticket.ID)
	assert.Equal(t, "PN-042", ticket.Number)
	assert.Equal(t, "passport_new", ticket.ServiceCode)
	assert.Equal(t, domain.TicketStatusNew, ticket.Status)
	assert.Equal(t, int32(42), counter.LastNumber, "counter must move to the issued number")
}

func TestRequestService_FirstTicketOfTheDay(t *testing.T) {
	t.Parallel()

	svc, m := service(t)

	tax := &domain.Service{ServiceCode: "tax_registration", Prefix: "TR", IsActive: true}
	counter := &domain.TicketCounter{ServiceCode: "tax_registration"} // new day, nothing issued yet

	m.repo.EXPECT().
		CreateTicket(mock.Anything, "tax_registration", mock.Anything).
		RunAndReturn(callCreateFn(tax, counter)).
		Once()

	ticket, err := svc.RequestService(t.Context(), "tax_registration")

	require.NoError(t, err)
	assert.Equal(t, "TR-001", ticket.Number)
}

func TestRequestService_RejectsInactiveService(t *testing.T) {
	t.Parallel()

	svc, m := service(t)

	complaint := &domain.Service{ServiceCode: "complaint", Prefix: "CO", IsActive: false}
	counter := &domain.TicketCounter{ServiceCode: "complaint", LastNumber: 5}

	m.repo.EXPECT().
		CreateTicket(mock.Anything, "complaint", mock.Anything).
		RunAndReturn(callCreateFn(complaint, counter)).
		Once()

	ticket, err := svc.RequestService(t.Context(), "complaint")

	require.ErrorIs(t, err, services.ErrRequestService)
	require.ErrorIs(t, err, domain.ErrServiceInactive)
	assert.Nil(t, ticket)
	assert.Equal(t, int32(5), counter.LastNumber, "no number may be used for an inactive service")
}

func TestRequestService_WrapsServiceNotFound(t *testing.T) {
	t.Parallel()

	svc, m := service(t)

	m.repo.EXPECT().
		CreateTicket(mock.Anything, "unknown", mock.Anything).
		Return(nil, domain.ErrServiceNotFound).
		Once()

	ticket, err := svc.RequestService(t.Context(), "unknown")

	require.ErrorIs(t, err, services.ErrRequestService)
	require.ErrorIs(t, err, domain.ErrServiceNotFound)
	assert.Nil(t, ticket)
}

func TestRequestService_WrapsRepositoryError(t *testing.T) {
	t.Parallel()

	svc, m := service(t)

	m.repo.EXPECT().
		CreateTicket(mock.Anything, "passport_new", mock.Anything).
		Return(nil, errDB).
		Once()

	ticket, err := svc.RequestService(t.Context(), "passport_new")

	require.ErrorIs(t, err, services.ErrRequestService)
	require.ErrorIs(t, err, errDB)
	assert.Nil(t, ticket)
}
