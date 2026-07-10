package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"plaza-mia-api/internal/models"
)

// ── mock del repositorio (implementa storage.FidelizacionRepository) ───────────

type mockFidelizacionRepo struct {
	mock.Mock
}

func (m *mockFidelizacionRepo) BuscarJugadorPorUsuarioID(usuarioID uint) (models.Jugador, bool) {
	args := m.Called(usuarioID)
	return args.Get(0).(models.Jugador), args.Bool(1)
}

func (m *mockFidelizacionRepo) CrearJugador(j models.Jugador) models.Jugador {
	args := m.Called(j)
	return args.Get(0).(models.Jugador)
}

func (m *mockFidelizacionRepo) ActualizarJugador(id uint, datos models.Jugador) (models.Jugador, bool) {
	args := m.Called(id, datos)
	return args.Get(0).(models.Jugador), args.Bool(1)
}

func (m *mockFidelizacionRepo) ListarRecompensas() []models.Recompensa {
	args := m.Called()
	return args.Get(0).([]models.Recompensa)
}

func (m *mockFidelizacionRepo) BuscarRecompensaPorID(id uint) (models.Recompensa, bool) {
	args := m.Called(id)
	return args.Get(0).(models.Recompensa), args.Bool(1)
}

func (m *mockFidelizacionRepo) RegistrarCanje(c models.CanjeRecompensa) (models.CanjeRecompensa, error) {
	args := m.Called(c)
	return args.Get(0).(models.CanjeRecompensa), args.Error(1)
}

func (m *mockFidelizacionRepo) ListarCanjesPorJugador(jugadorID uint) []models.CanjeRecompensa {
	args := m.Called(jugadorID)
	return args.Get(0).([]models.CanjeRecompensa)
}

func (m *mockFidelizacionRepo) ContarReservasUltimos30Dias(usuarioID uint) int {
	args := m.Called(usuarioID)
	return args.Int(0)
}

// ── tests: perfil ────────────────────────────────────────────────────────────

func TestObtenerOCrearPerfil_Existente(t *testing.T) {
	repo := new(mockFidelizacionRepo)
	reservaRepo := new(mockReservaRepo) // reutilizado de reserva_test.go, mismo paquete
	svc := NuevoFidelizacionService(repo, reservaRepo)

	repo.On("BuscarJugadorPorUsuarioID", uint(1)).Return(models.Jugador{ID: 10, UsuarioID: 1}, true)

	j := svc.ObtenerOCrearPerfil(1)

	assert.Equal(t, uint(10), j.ID)
	repo.AssertNotCalled(t, "CrearJugador", mock.Anything)
}

func TestObtenerOCrearPerfil_Nuevo(t *testing.T) {
	repo := new(mockFidelizacionRepo)
	reservaRepo := new(mockReservaRepo)
	svc := NuevoFidelizacionService(repo, reservaRepo)

	repo.On("BuscarJugadorPorUsuarioID", uint(2)).Return(models.Jugador{}, false)
	repo.On("CrearJugador", mock.MatchedBy(func(j models.Jugador) bool {
		return j.UsuarioID == 2 && j.Nivel == models.NivelBronze
	})).Return(models.Jugador{ID: 20, UsuarioID: 2, Nivel: models.NivelBronze})

	j := svc.ObtenerOCrearPerfil(2)

	assert.Equal(t, uint(20), j.ID)
	repo.AssertExpectations(t)
}

// ── tests: AgregarPuntos y calculo de nivel ────────────────────────────────────

func TestAgregarPuntos_SubeDeNivel(t *testing.T) {
	repo := new(mockFidelizacionRepo)
	reservaRepo := new(mockReservaRepo)
	svc := NuevoFidelizacionService(repo, reservaRepo)

	repo.On("BuscarJugadorPorUsuarioID", uint(3)).Return(models.Jugador{ID: 30, UsuarioID: 3, PuntosTotales: 0}, true)
	reservaRepo.On("ContarReservasUltimos30Dias", uint(3)).Return(10) // 10+ = Gold

	repo.On("ActualizarJugador", uint(30), mock.MatchedBy(func(j models.Jugador) bool {
		return j.PuntosTotales == 20 && j.Nivel == models.NivelGold
	})).Return(models.Jugador{ID: 30, UsuarioID: 3, PuntosTotales: 20, Nivel: models.NivelGold}, true)

	j, err := svc.AgregarPuntos(3, 20)

	assert.NoError(t, err)
	assert.Equal(t, models.NivelGold, j.Nivel)
}

// ── tests: canje de recompensas ─────────────────────────────────────────────

func TestCanjearRecompensa_PuntosInsuficientes(t *testing.T) {
	repo := new(mockFidelizacionRepo)
	reservaRepo := new(mockReservaRepo)
	svc := NuevoFidelizacionService(repo, reservaRepo)

	repo.On("BuscarJugadorPorUsuarioID", uint(4)).Return(models.Jugador{ID: 40, UsuarioID: 4, PuntosTotales: 10}, true)
	repo.On("BuscarRecompensaPorID", uint(1)).Return(models.Recompensa{ID: 1, PuntosRequeridos: 100, Activa: true}, true)

	_, err := svc.CanjearRecompensa(4, 1)

	assert.ErrorIs(t, err, ErrPuntosInsuficientes)
	repo.AssertNotCalled(t, "RegistrarCanje", mock.Anything)
}

func TestCanjearRecompensa_OK(t *testing.T) {
	repo := new(mockFidelizacionRepo)
	reservaRepo := new(mockReservaRepo)
	svc := NuevoFidelizacionService(repo, reservaRepo)

	repo.On("BuscarJugadorPorUsuarioID", uint(5)).Return(models.Jugador{ID: 50, UsuarioID: 5, PuntosTotales: 150}, true)
	repo.On("BuscarRecompensaPorID", uint(2)).Return(models.Recompensa{ID: 2, PuntosRequeridos: 100, Activa: true}, true)
	repo.On("ActualizarJugador", uint(50), mock.Anything).Return(models.Jugador{}, true)
	repo.On("RegistrarCanje", mock.MatchedBy(func(c models.CanjeRecompensa) bool {
		return c.JugadorID == 50 && c.RecompensaID == 2
	})).Return(models.CanjeRecompensa{ID: 1, JugadorID: 50, RecompensaID: 2}, nil)

	canje, err := svc.CanjearRecompensa(5, 2)

	assert.NoError(t, err)
	assert.Equal(t, uint(1), canje.ID)
}

func TestCanjearRecompensa_RecompensaInactiva(t *testing.T) {
	repo := new(mockFidelizacionRepo)
	reservaRepo := new(mockReservaRepo)
	svc := NuevoFidelizacionService(repo, reservaRepo)

	repo.On("BuscarJugadorPorUsuarioID", uint(6)).Return(models.Jugador{ID: 60, UsuarioID: 6, PuntosTotales: 500}, true)
	repo.On("BuscarRecompensaPorID", uint(3)).Return(models.Recompensa{ID: 3, PuntosRequeridos: 50, Activa: false}, true)

	_, err := svc.CanjearRecompensa(6, 3)

	assert.ErrorIs(t, err, ErrNoEncontrado)
}
