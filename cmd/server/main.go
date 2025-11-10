package main

import (
    "context"
    "log"
    "net/http"
    "os"
    "time"

    "github.com/gorilla/mux"
    "github.com/joho/godotenv"
    "go.mongodb.org/mongo-driver/mongo"
    "go.mongodb.org/mongo-driver/mongo/options"
  	"github.com/neelRajesh95/notes-app/internal/handlers"
	"github.com/neelRajesh95/notes-app/internal/middleware"
)

func main() {
    godotenv.Load()

    client, err := mongo.Connect(context.TODO(), options.Client().ApplyURI(os.Getenv("MONGO_URI")))
    if err != nil {
        log.Fatal(err)
    }
    db := client.Database(os.Getenv("DB_NAME"))

    r := mux.NewRouter()

    // Public routes
    r.HandleFunc("/register", handlers.Register(db)).Methods("POST")
    r.HandleFunc("/login", handlers.Login(db)).Methods("POST")

    // Protected routes
    s := r.PathPrefix("/notes").Subrouter()
    s.Use(middleware.JWTAuth)
    s.HandleFunc("", handlers.CreateNote(db)).Methods("POST")
    s.HandleFunc("", handlers.ListNotes(db)).Methods("GET")
    s.HandleFunc("/{id}", handlers.GetNote(db)).Methods("GET")
    s.HandleFunc("/{id}", handlers.UpdateNote(db)).Methods("PUT")
    s.HandleFunc("/{id}", handlers.DeleteNote(db)).Methods("DELETE")

    // 🆕 File Upload (protected)
    s.HandleFunc("/upload", handlers.UploadHandler).Methods("POST")

    // 🖼️ Serve uploaded files
    fs := http.FileServer(http.Dir("./uploads"))
    r.PathPrefix("/files/").Handler(http.StripPrefix("/files/", fs))

    log.Println("Server started at", time.Now(), "on port", os.Getenv("PORT"))
    http.ListenAndServe(":"+os.Getenv("PORT"), r)
}
