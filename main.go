package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// 1. Cargar el .env
	if err := godotenv.Load(); err != nil {
		log.Println("No se encontró .env, usando variables del sistema")
	}

	// 2. Leer el puerto
	port := os.Getenv("API_PORT")
	if port == "" {
		port = "8888"
	}

	// 3. Crear el servidor Echo
	e := echo.New()

	// 4. Agregar middlewares básicos
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// 5. Crear una ruta de prueba
	e.GET("/", func(c echo.Context) error {
		return c.JSON(200, map[string]string{
			"message": "Beer API funcionando!",
		})
	})

	// 6. Levantar el servidor
	fmt.Printf("Servidor corriendo en el puerto %s\n", port)
	e.Logger.Fatal(e.Start(":" + port))
}
