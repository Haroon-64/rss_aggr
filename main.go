package main

import (
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
)

func main() {
	
	godotenv.Load(".env")
	port:=os.Getenv("PORT")
	if port ==""{
		log.Fatal("port not defined")
	}

	router := chi.NewRouter() // mux obj

	router.Use(
		cors.Handler(cors.Options{
			AllowedOrigins: []string{"https://*","http://*"},
			AllowedMethods: []string{"GET","POST","PUT","DELETE","OPTIONS"},
			AllowedHeaders: []string{"*"},
			AllowCredentials: false,
			MaxAge: 300,
	}))


	v1Router := chi.NewRouter()
	v1Router.Get("/ready",handlerReady)

	router.Mount("/v1",v1Router)

	server := &http.Server{
		Handler: router,
		Addr: ":"+ port,
	}
	log.Printf("server at %s",port)

	// blocking loop till error
	err := server.ListenAndServe()
	if err!=nil{
		log.Fatal(err)
	}
}
