package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/glebarez/sqlite"
	"github.com/go-chi/chi/v5"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"plaza-mia-api/internal/handlers"
	"plaza-mia-api/internal/middleware"
	"plaza-mia-api/internal/models"
	"plaza-mia-api/internal/service"
	"plaza-mia-api/internal/storage"
)

// abrirBD elige el driver segun la variable de entorno DB_DRIVER.
// - "postgres": usa DATABASE_URL (asi corre en docker-compose, Hito 3).
// - cualquier otro valor o vacio: usa SQLite local con DB_PATH (desarrollo sin Docker).
func abrirBD() (*gorm.DB, error) {
	driver := os.Getenv("DB_DRIVER")
	if driver == "" {
		driver = "sqlite"
	}

	switch driver {
	case "postgres":
		dsn := os.Getenv("DATABASE_URL")
		if dsn == "" {
			log.Fatal("DATABASE_URL es requerido cuando DB_DRIVER=postgres")
		}
		fmt.Println("Conectando a PostgreSQL...")
		return gorm.Open(postgres.Open(dsn), &gorm.Config{})
	default:
		dbPath := os.Getenv("DB_PATH")
		if dbPath == "" {
			dbPath = "plaza_mia.db" // desarrollo local
		}
		fmt.Println("Conectando a SQLite en", dbPath)
		return gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	}
}

func main() {
	// 1. Abrir BD
	db, err := abrirBD()
	if err != nil {
		log.Fatal("Error abriendo BD:", err)
	}

	// 2. AutoMigrate (crea las tablas)
	db.AutoMigrate(
		&models.Usuario{},
		&models.Cancha{},
		&models.Reserva{},
		&models.Jugador{},
		&models.Recompensa{},
		&models.CanjeRecompensa{},
	)

	// 3. Construir capas
	almacen := storage.NuevoAlmacenSQLite(db)
	almacen.SembrarSiVacio()

	canchasSvc := service.NuevoCanchaService(almacen)
	reservasSvc := service.NuevoReservaService(almacen)
	fidelizacionSvc := service.NuevoFidelizacionService(almacen, almacen)
	authSvc := service.NuevoAuthService(almacen)

	srv := handlers.NewServer(canchasSvc, reservasSvc, fidelizacionSvc, authSvc)

	// 4. Router
	r := chi.NewRouter()
	r.Use(middleware.CORS)

	r.Post("/api/v1/auth/register", srv.Registrar)
	r.Post("/api/v1/auth/login", srv.Login)

	r.Group(func(r chi.Router) {
		r.Use(middleware.Auth(authSvc))

		// ── Rutas para cualquier usuario autenticado (jugador o administrador) ──
		r.Get("/api/v1/canchas", srv.ListarCanchas)
		r.Get("/api/v1/canchas/disponibilidad", srv.CanchasDisponibles)
		r.Get("/api/v1/canchas/{id}", srv.ObtenerCancha)
		r.Get("/api/v1/reservas", srv.ListarReservas)
		r.Get("/api/v1/reservas/{id}", srv.ObtenerReserva)
		r.Post("/api/v1/reservas", srv.CrearReserva)
		r.Delete("/api/v1/reservas/{id}", srv.CancelarReserva)
		r.Get("/api/v1/reservas/mis-reservas", srv.MisReservas)
		r.Get("/api/v1/fidelizacion/perfil", srv.MiPerfil)
		r.Get("/api/v1/fidelizacion/recompensas", srv.ListarRecompensas)
		r.Post("/api/v1/fidelizacion/canjear", srv.CanjearRecompensa)
		r.Get("/api/v1/fidelizacion/canjes", srv.HistorialCanjes)

		// ── Rutas exclusivas de administrador (segundo rol funcionando) ──
		r.Group(func(r chi.Router) {
			r.Use(middleware.SoloAdmin)
			r.Post("/api/v1/canchas", srv.CrearCancha)
			r.Put("/api/v1/canchas/{id}", srv.ActualizarCancha)
			r.Delete("/api/v1/canchas/{id}", srv.BorrarCancha)
		})
	})

	fmt.Println("Servidor en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
