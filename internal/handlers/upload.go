package handlers

import (
    "fmt"
    "io"
    "net/http"
    "os"
    "path/filepath"

    "github.com/google/uuid"
)

// UploadHandler handles file uploads
func UploadHandler(w http.ResponseWriter, r *http.Request) {
    // Parse uploaded form data
    err := r.ParseMultipartForm(20 << 20) // 20 MB limit
    if err != nil {
        http.Error(w, "File too large or bad request", http.StatusBadRequest)
        return
    }

    file, handler, err := r.FormFile("file")
    if err != nil {
        http.Error(w, "File not found in request", http.StatusBadRequest)
        return
    }
    defer file.Close()

    // Ensure uploads directory exists
    if _, err := os.Stat("uploads"); os.IsNotExist(err) {
        os.Mkdir("uploads", os.ModePerm)
    }

    // Generate unique file name
    fileExt := filepath.Ext(handler.Filename)
    fileName := uuid.New().String() + fileExt
    filePath := filepath.Join("uploads", fileName)

    // Save file
    dst, err := os.Create(filePath)
    if err != nil {
        http.Error(w, "Unable to save file", http.StatusInternalServerError)
        return
    }
    defer dst.Close()
    io.Copy(dst, file)

    // Return file URL
    fileURL := fmt.Sprintf("/files/%s", fileName)
    w.WriteHeader(http.StatusCreated)
    w.Header().Set("Content-Type", "application/json")
    w.Write([]byte(fmt.Sprintf(`{"message": "File uploaded", "url": "%s"}`, fileURL)))
}
