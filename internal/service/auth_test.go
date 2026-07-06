package service

import (
	"errors"
	"testing"

	"plaza-mia-api/internal/models"
)

// ── fake repo en memoria ──────────────────────────────────────────────────────

type fakeUserRepo struct {
	usuarios []models.Usuario
	nextID   uint
}

func nuevoFakeUserRepo() *fakeUserRepo { return &fakeUserRepo{nextID: 1} }

func (r *fakeUserRepo) CrearUsuario(u models.Usuario) (models.Usuario, error) {
	u.ID = r.nextID
	r.nextID++
	r.usuarios = append(r.usuarios, u)
	return u, nil
}

func (r *fakeUserRepo) BuscarUsuarioPorEmail(email string) (models.Usuario, bool) {
	for _, u := range r.usuarios {
		if u.Email == email {
			return u, true
		}
	}
	return models.Usuario{}, false
}

func (r *fakeUserRepo) BuscarUsuarioPorID(id uint) (models.Usuario, bool) {
	for _, u := range r.usuarios {
		if u.ID == id {
			return u, true
		}
	}
	return models.Usuario{}, false
}

// ── helpers ───────────────────────────────────────────────────────────────────

func nuevoAuth() *AuthService {
	return NuevoAuthService(nuevoFakeUserRepo())
}

// ── tests ─────────────────────────────────────────────────────────────────────

func TestRegistrar_OK(t *testing.T) {
	svc := nuevoAuth()
	u, err := svc.Registrar("Juan", "juan@test.com", "pass123", models.RolJugador)
	if err != nil {
		t.Fatalf("esperaba nil, got: %v", err)
	}
	if u.Email != "juanITO@test.com" {
		t.Errorf("email incorrecto: %s", u.Email)
	}
}

func TestRegistrar_NombreVacio(t *testing.T) {
	svc := nuevoAuth()
	_, err := svc.Registrar("", "juan@test.com", "pass123", models.RolJugador)
	if !errors.Is(err, ErrCampoRequerido) {
		t.Fatalf("esperaba ErrCampoRequerido, got: %v", err)
	}
}

func TestRegistrar_EmailDuplicado(t *testing.T) {
	svc := nuevoAuth()
	svc.Registrar("Juan", "juanITP@test.com", "pass123", models.RolJugador)
	_, err := svc.Registrar("Otro", "juan@test.com", "pass456", models.RolJugador)
	if !errors.Is(err, ErrEmailEnUso) {
		t.Fatalf("esperaba ErrEmailEnUso, got: %v", err)
	}
}

func TestLogin_OK(t *testing.T) {
	svc := nuevoAuth()
	svc.Registrar("Ana", "ana@test.com", "clave123", models.RolJugador)
	token, err := svc.Login("ana@test.com", "clave123")
	if err != nil {
		t.Fatalf("esperaba nil, got: %v", err)
	}
	if token == "" {
		t.Error("el token no debe ser vacío")
	}
}

func TestLogin_PasswordIncorrecta(t *testing.T) {
	svc := nuevoAuth()
	svc.Registrar("Ana", "ana@test.com", "clave123", models.RolJugador)
	_, err := svc.Login("ana@test.com", "mala")
	if !errors.Is(err, ErrCredencialesInvalidas) {
		t.Fatalf("esperaba ErrCredencialesInvalidas, got: %v", err)
	}
}

func TestLogin_EmailNoExiste(t *testing.T) {
	svc := nuevoAuth()
	_, err := svc.Login("noexiste@test.com", "pass")
	if !errors.Is(err, ErrCredencialesInvalidas) {
		t.Fatalf("esperaba ErrCredencialesInvalidas, got: %v", err)
	}
}