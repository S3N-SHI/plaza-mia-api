package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"plaza-mia-api/internal/models"
)

// ── mock del repositorio (implementa storage.ReservaRepository) ────────────────

type mockReservaRepo struct {
	mock.Mock
}

func (m *mockReservaRepo) ListarReservas() []models.Reserva {
	args := m.Called()
	return args.Get(0).([]models.Reserva)
}

func (m *mockReservaRepo) BuscarReservaPorID(id uint) (models.Reserva, bool) {
	args := m.Called(id)
	return args.Get(0).(models.Reserva), args.Bool(1)
}

func (m *mockReservaRepo) CrearReserva(r models.Reserva) models.Reserva {
	args := m.Called(r)
	return args.Get(0).(models.Reserva)
}

func (m *mockReservaRepo) CancelarReserva(id uint) bool {
	args := m.Called(id)
	return args.Bool(0)
}

func (m *mockReservaRepo) ListarReservasPorUsuario(usuarioID uint) []models.Reserva {
	args := m.Called(usuarioID)
	return args.Get(0).([]models.Reserva)
}

func (m *mockReservaRepo) ExisteConflicto(canchaID uint, fecha time.Time, horaInicio, horaFin time.Time, excluirID uint) bool {
	args := m.Called(canchaID, fecha, horaInicio, horaFin, excluirID)
	return args.Bool(0)
}

// ── tests: Crear ────────────────────────────────────────────────────────────

func TestCrear_OK(t *testing.T) {
	repo := new(mockReservaRepo)
	svc := NuevoReservaService(repo)

	fecha := time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC)
	hi := time.Date(0, 1, 1, 10, 0, 0, 0, time.UTC)
	hf := time.Date(0, 1, 1, 11, 0, 0, 0, time.UTC)
	entrada := models.Reserva{CanchaID: 1, UsuarioID: 1, Fecha: fecha, HoraInicio: hi, HoraFin: hf}
	esperado := entrada
	esperado.ID = 99
	esperado.Estado = models.EstadoPendiente

	repo.On("ExisteConflicto", uint(1), fecha, hi, hf, uint(0)).Return(false)
	repo.On("CrearReserva", mock.MatchedBy(func(r models.Reserva) bool {
		return r.Estado == models.EstadoPendiente
	})).Return(esperado)

	resultado, err := svc.Crear(entrada)

	assert.NoError(t, err)
	assert.Equal(t, uint(99), resultado.ID)
	repo.AssertExpectations(t)
}

func TestCrear_ConflictoHorario(t *testing.T) {
	repo := new(mockReservaRepo)
	svc := NuevoReservaService(repo)

	fecha := time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC)
	hi := time.Date(0, 1, 1, 10, 0, 0, 0, time.UTC)
	hf := time.Date(0, 1, 1, 11, 0, 0, 0, time.UTC)
	entrada := models.Reserva{CanchaID: 1, UsuarioID: 1, Fecha: fecha, HoraInicio: hi, HoraFin: hf}

	repo.On("ExisteConflicto", uint(1), fecha, hi, hf, uint(0)).Return(true)

	_, err := svc.Crear(entrada)

	assert.ErrorIs(t, err, ErrConflictoHorario)
	repo.AssertNotCalled(t, "CrearReserva", mock.Anything)
}

func TestCrear_CampoRequerido(t *testing.T) {
	repo := new(mockReservaRepo)
	svc := NuevoReservaService(repo)

	_, err := svc.Crear(models.Reserva{}) // sin CanchaID ni UsuarioID

	assert.ErrorIs(t, err, ErrCampoRequerido)
	repo.AssertNotCalled(t, "ExisteConflicto", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestCrear_FechaInvalida(t *testing.T) {
	repo := new(mockReservaRepo)
	svc := NuevoReservaService(repo)

	hi := time.Date(0, 1, 1, 11, 0, 0, 0, time.UTC)
	hf := time.Date(0, 1, 1, 10, 0, 0, 0, time.UTC) // fin antes que inicio
	entrada := models.Reserva{CanchaID: 1, UsuarioID: 1, Fecha: time.Now(), HoraInicio: hi, HoraFin: hf}

	_, err := svc.Crear(entrada)

	assert.ErrorIs(t, err, ErrFechaInvalida)
}

// ── tests: Cancelar ─────────────────────────────────────────────────────────

func TestCancelar_NoEncontrado(t *testing.T) {
	repo := new(mockReservaRepo)
	svc := NuevoReservaService(repo)

	repo.On("BuscarReservaPorID", uint(5)).Return(models.Reserva{}, false)

	err := svc.Cancelar(5)

	assert.ErrorIs(t, err, ErrNoEncontrado)
}

func TestCancelar_YaCancelada(t *testing.T) {
	repo := new(mockReservaRepo)
	svc := NuevoReservaService(repo)

	repo.On("BuscarReservaPorID", uint(5)).Return(models.Reserva{ID: 5, Estado: models.EstadoCancelada}, true)

	err := svc.Cancelar(5)

	assert.ErrorIs(t, err, ErrCampoRequerido)
	repo.AssertNotCalled(t, "CancelarReserva", mock.Anything)
}

func TestCancelar_OK(t *testing.T) {
	repo := new(mockReservaRepo)
	svc := NuevoReservaService(repo)

	repo.On("BuscarReservaPorID", uint(5)).Return(models.Reserva{ID: 5, Estado: models.EstadoPendiente}, true)
	repo.On("CancelarReserva", uint(5)).Return(true)

	err := svc.Cancelar(5)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

// ── tests: CalcularPuntos (regla de negocio de fidelizacion) ──────────────────

func TestCalcularPuntos_BajaDemanda(t *testing.T) {
	martes := time.Date(2026, 7, 14, 0, 0, 0, 0, time.UTC) // 14 jul 2026 es martes
	hora := time.Date(0, 1, 1, 15, 0, 0, 0, time.UTC)      // antes de las 18h

	puntos := CalcularPuntos(martes, hora)

	assert.Equal(t, 20, puntos)
}

func TestCalcularPuntos_HoraPico(t *testing.T) {
	martes := time.Date(2026, 7, 14, 0, 0, 0, 0, time.UTC)
	hora := time.Date(0, 1, 1, 19, 0, 0, 0, time.UTC) // despues de las 18h

	puntos := CalcularPuntos(martes, hora)

	assert.Equal(t, 10, puntos)
}
