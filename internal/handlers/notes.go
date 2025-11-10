package handlers

import (
    "context"
    "encoding/json"
    "net/http"
    "time"

    "github.com/gorilla/mux"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/bson/primitive"
    "go.mongodb.org/mongo-driver/mongo"
)

type Note struct {
    ID      primitive.ObjectID `bson:"_id,omitempty" json:"id"`
    Title   string             `json:"title"`
    Content string             `json:"content"`
    Created time.Time          `json:"created"`
}

// Create a note
func CreateNote(db *mongo.Database) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var note Note
        json.NewDecoder(r.Body).Decode(&note)
        note.Created = time.Now()

        _, err := db.Collection("notes").InsertOne(context.TODO(), note)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        w.WriteHeader(http.StatusCreated)
        json.NewEncoder(w).Encode(note)
    }
}

// List all notes
func ListNotes(db *mongo.Database) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        cur, err := db.Collection("notes").Find(context.TODO(), bson.M{})
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        defer cur.Close(context.TODO())

        var notes []Note
        for cur.Next(context.TODO()) {
            var n Note
            cur.Decode(&n)
            notes = append(notes, n)
        }
        json.NewEncoder(w).Encode(notes)
    }
}

// Get one note by ID
func GetNote(db *mongo.Database) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        idParam := mux.Vars(r)["id"]
        id, err := primitive.ObjectIDFromHex(idParam)
        if err != nil {
            http.Error(w, "invalid id", http.StatusBadRequest)
            return
        }

        var note Note
        err = db.Collection("notes").FindOne(context.TODO(), bson.M{"_id": id}).Decode(&note)
        if err != nil {
            http.Error(w, "note not found", http.StatusNotFound)
            return
        }
        json.NewEncoder(w).Encode(note)
    }
}

// Update a note
func UpdateNote(db *mongo.Database) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        idParam := mux.Vars(r)["id"]
        id, err := primitive.ObjectIDFromHex(idParam)
        if err != nil {
            http.Error(w, "invalid id", http.StatusBadRequest)
            return
        }

        var updated Note
        json.NewDecoder(r.Body).Decode(&updated)

        _, err = db.Collection("notes").UpdateOne(
            context.TODO(),
            bson.M{"_id": id},
            bson.M{"$set": bson.M{
                "title":   updated.Title,
                "content": updated.Content,
            }},
        )
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        json.NewEncoder(w).Encode(map[string]string{"message": "updated"})
    }
}

// Delete a note
func DeleteNote(db *mongo.Database) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        idParam := mux.Vars(r)["id"]
        id, err := primitive.ObjectIDFromHex(idParam)
        if err != nil {
            http.Error(w, "invalid id", http.StatusBadRequest)
            return
        }

        _, err = db.Collection("notes").DeleteOne(context.TODO(), bson.M{"_id": id})
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        json.NewEncoder(w).Encode(map[string]string{"message": "deleted"})
    }
}
