package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"plaza-mia-api/internal/models"
)

// ── mock del repositorio (implementa storage.CanchaRepository) ─────────────────

type mockCanchaRepo struct {
	mock.Mock
}

func (m *mockCanchaRepo) ListarCanchas() []models.Cancha {
	args := m.Called()
	return args.Get(0).([]models.Cancha)
}

func (m *mockCanchaRepo) BuscarCanchaPorID(id uint) (models.Cancha, bool) {
	args := m.Called(id)
	return args.Get(0).(models.Cancha), args.Bool(1)
}

func (m *mockCanchaRepo) CrearCancha(c models.Cancha) models.Cancha {
	args := m.Called(c)
	return args.Get(0).(models.Cancha)
}

func (m *mockCanchaRepo) ActualizarCancha(id uint, datos models.Cancha) (models.Cancha, bool) {
	args := m.Called(id, datos)
	return args.Get(0).(models.Cancha), args.Bool(1)
}

func (m *mockCanchaRepo) BorrarCancha(id uint) bool {
	args := m.Called(id)
	return args.Bool(0)
}

func (m *mockCanchaRepo) ListarCanchasDisponibles(fecha time.Time, horaInicio, horaFin time.Time) []models.Cancha {
	args := m.Called(fecha, horaInicio, horaFin)
	return args.Get(0).([]models.Cancha)
}

// ── tests: Crear ─────────────────────────────────────────────────────────────

func TestCrearCancha_OK(t *testing.T) {
	repo := new(mockCanchaRepo)
	svc := NuevoCanchaService(repo)

	entrada := models.Cancha{Nombre: "Padel 4", Deporte: models.DeportePadel, PrecioHora: 15}
	repo.On("CrearCancha", entrada).Return(models.Cancha{ID: 6, Nombre: "Padel 4", Deporte: models.DeportePadel, PrecioHora: 15})

	c, err := svc.Crear(entrada)

	assert.NoError(t, err)
	assert.Equal(t, uint(6), c.ID)
}

func TestCrearCancha_NombreVacio(t *testing.T) {
	repo := new(mockCanchaRepo)
	svc := NuevoCanchaService(repo)

	_, err := svc.Crear(models.Cancha{Deporte: models.DeportePadel, PrecioHora: 10})

	assert.ErrorIs(t, err, ErrCampoRequerido)
}

func TestCrearCancha_PrecioNegativo(t *testing.T) {
	repo := new(mockCanchaRepo)
	svc := NuevoCanchaService(repo)

	_, err := svc.Crear(models.Cancha{Nombre: "X", Deporte: models.DeportePadel, PrecioHora: -5})

	assert.ErrorIs(t, err, ErrPrecioNegativo)
}

func TestCrearCancha_DeporteInvalido(t *testing.T) {
	repo := new(mockCanchaRepo)
	svc := NuevoCanchaService(repo)

	_, err := svc.Crear(models.Cancha{Nombre: "X", Deporte: "futbol", PrecioHora: 10})

	assert.ErrorIs(t, err, ErrCampoRequerido)
}

// ── tests: Borrar y disponibilidad ──────────────────────────────────────────

func TestBorrarCancha_NoEncontrada(t *testing.T) {
	repo := new(mockCanchaRepo)
	svc := NuevoCanchaService(repo)

	repo.On("BorrarCancha", uint(99)).Return(false)

	err := svc.Borrar(99)

	assert.ErrorIs(t, err, ErrNoEncontrado)
}

func TestBuscarDisponibles_RangoInvalido(t *testing.T) {
	repo := new(mockCanchaRepo)
	svc := NuevoCanchaService(repo)

	fecha := time.Now()
	hi := time.Date(0, 1, 1, 12, 0, 0, 0, time.UTC)
	hf := time.Date(0, 1, 1, 10, 0, 0, 0, time.UTC) // fin antes que inicio

	_, err := svc.BuscarDisponibles(fecha, hi, hf)

	assert.ErrorIs(t, err, ErrFechaInvalida)
}
