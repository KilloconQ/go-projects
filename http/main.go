// @title Go HTTP REST API
// @version 1.0
// @description API REST con autenticación JWT, SQLite y CRUD de usuarios
// @host localhost:8080
// @BasePath /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
package main

import (
	"http/config"
	_ "http/docs"
	"http/models"
	"http/router"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {
	// Inicializar base de datos y migrar esquema
	config.InitDatabase()
	config.DB.AutoMigrate(&models.User{})

	// Router principal
	r := mux.NewRouter()

	// Agregar rutas de tu aplicación
	api := router.SetupRouter()
	r.PathPrefix("/").Handler(api)

	// Ruta para Swagger UI (¡debe ir antes del PathPrefix!)
	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	// Iniciar servidor
	log.Println("Servidor ejecutándose en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
