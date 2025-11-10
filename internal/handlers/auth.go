package handlers

import (
    "context"
    "encoding/json"
    "net/http"
    "os"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "golang.org/x/crypto/bcrypt"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/mongo"
)

type User struct {
    ID       string `bson:"_id,omitempty" json:"id,omitempty"`
    Email    string `bson:"email" json:"email"`
    Password string `bson:"password" json:"password,omitempty"`
}

// Register a new user
func Register(db *mongo.Database) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var user User
        json.NewDecoder(r.Body).Decode(&user)

        // Check if user exists
        var existing User
        err := db.Collection("users").FindOne(context.TODO(), bson.M{"email": user.Email}).Decode(&existing)
        if err == nil {
            http.Error(w, "User already exists", http.StatusBadRequest)
            return
        }

        // Hash password
        hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        user.Password = string(hash)

        _, err = db.Collection("users").InsertOne(context.TODO(), user)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        w.WriteHeader(http.StatusCreated)
        json.NewEncoder(w).Encode(map[string]string{"message": "User registered successfully"})
    }
}

// Login handler
func Login(db *mongo.Database) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var creds User
        json.NewDecoder(r.Body).Decode(&creds)

        var user User
        err := db.Collection("users").FindOne(context.TODO(), bson.M{"email": creds.Email}).Decode(&user)
        if err != nil {
            http.Error(w, "Invalid credentials", http.StatusUnauthorized)
            return
        }

        err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(creds.Password))
        if err != nil {
            http.Error(w, "Invalid credentials", http.StatusUnauthorized)
            return
        }

        token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
            "email": user.Email,
            "exp":   time.Now().Add(time.Hour * 24).Unix(),
        })

        tokenString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        json.NewEncoder(w).Encode(map[string]string{"token": tokenString})
    }
}
