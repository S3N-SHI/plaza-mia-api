package handlers

import (
	"encoding/json"
	"net/http"

	"plaza-mia-api/internal/models"
)

type registrarRequest struct {
	Nombre   string `json:"nombre"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Registrar SIEMPRE crea usuarios con rol jugador. El registro publico
// nunca puede crear administradores: eso evita que cualquier persona se
// autoasigne el rol admin enviando {"rol":"administrador"} en el body.
// Un administrador se crea por seed (ver storage.SembrarSiVacio) o
// promoviendo manualmente el campo `rol` en la base de datos.
func (s *Server) Registrar(w http.ResponseWriter, r *http.Request) {
	var req registrarRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, http.StatusBadRequest, "JSON invalido: "+err.Error())
		return
	}
	usuario, err := s.Auth.Registrar(req.Nombre, req.Email, req.Password, models.RolJugador)
	if err != nil {
		RespondError(w, statusDeError(err), err.Error())
		return
	}
	RespondJSON(w, http.StatusCreated, usuario)
}

func (s *Server) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, http.StatusBadRequest, "JSON invalido: "+err.Error())
		return
	}
	token, err := s.Auth.Login(req.Email, req.Password)
	if err != nil {
		RespondError(w, statusDeError(err), err.Error())
		return
	}
	RespondJSON(w, http.StatusOK, map[string]string{"token": token})
}
