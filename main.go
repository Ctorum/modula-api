package main

import (
	"log"
	"os"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	api "modula-api/internal"
	"modula-api/internal/auth"
	"modula-api/internal/infra"
)

func main() {
	log.Println("Starting: loading settings")
	api.LoadSettings()
	auth.MustInitJWT()
	auth.InitLoginLimiter()
	log.Println("Starting: connecting to database")
	infra.InitDatabase()
	api.Migrate()
	api.Seed()
	log.Println("Starting: all init done, binding server")

	r := gin.Default()
	if err := r.SetTrustedProxies(list("TRUSTED_PROXIES")); err != nil {
		log.Fatalf("TRUSTED_PROXIES: %v", err)
	}
	r.Use(cors.New(corsConfig()))

	api.SetupRoutes(r.Group(""))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Fatal(r.Run(":" + port))
}

func corsConfig() cors.Config {
	return cors.Config{
		AllowOrigins:  list("CORS_ORIGIN"),
		AllowMethods:  []string{"GET", "PUT", "PATCH", "POST", "DELETE", "OPTIONS"},
		AllowHeaders:  []string{"Content-Type", "Authorization"},
		ExposeHeaders: []string{"Retry-After"},
		AllowWildcard: true,
	}
}

func list(name string) []string {
	var out []string
	for _, v := range strings.Split(os.Getenv(name), ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}
