package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Haroon-64/rss_aggr/internal/database"
	"github.com/go-chi/chi"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"

	_ "github.com/lib/pq" // not called
)

type apiConfig struct{
	DB *database.Queries
}

func main() {
	
	godotenv.Load(".env")
	port:=os.Getenv("PORT")
	if port ==""{
		log.Fatal("port not defined")
	}

	db := os.Getenv("DB_URL")
	if db==""{
		log.Fatal("db url not found")
	}
	connection,err:=sql.Open("postgres",db)
	if err!=nil{
		log.Fatal("failed to connect to db", err)
	}

 
	apiCfg := apiConfig{
		DB: database.New(connection),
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
	v1Router.Post("/users",apiCfg.handlerCreateUser)
	v1Router.Get("/users",apiCfg.middlewareAuth(apiCfg.handlerGetUser))
	v1Router.Post("/feeds",apiCfg.middlewareAuth(apiCfg.handlerCreateFeed))
	v1Router.Get("/feeds",apiCfg.handlerGetFeeds)
	v1Router.Post("/feed_follows",apiCfg.middlewareAuth(apiCfg.handlerCreateFeedFollow))
	v1Router.Get("/feed_follows",apiCfg.middlewareAuth(apiCfg.handlerGetFeedFollows))
	v1Router.Delete("/feed_follows/{feedFollowId}",apiCfg.middlewareAuth(apiCfg.handlerDeleteFeedFollow))

	v1Router.Get("/posts",apiCfg.middlewareAuth(apiCfg.handlerGetPostsForUser))

	router.Mount("/v1",v1Router)

	server := &http.Server{
		Handler: router,
		Addr: ":"+ port,
	}
	log.Printf("server at %s",port)

	apiCfg.DB = database.New(connection)
	go startScrape(apiCfg.DB,10,time.Minute)

	// blocking loop till error
	err = server.ListenAndServe()
	if err!=nil{
		log.Fatal(err)
	}
}
