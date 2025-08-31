package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	uploadDir   = "./uploads"
	maxFileSize = 100 * 1024 * 1024 // 100MB
)

type FileRecord struct {
	ID           string
	Filename     string
	PasswordHash string
	Expiry       time.Time
}

var (
	files   = make(map[string]FileRecord)
	fileMux = &sync.RWMutex{}
)

func main() {
	// Create upload directory if not exists
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		log.Fatalf("Failed to create upload directory: %v", err)
	}
	
	// Start cleanup goroutine
	go cleanupExpiredFiles()
	
	// Set up routes with CORS middleware
	http.HandleFunc("/upload", corsMiddleware(uploadHandler))
	http.HandleFunc("/download/", corsMiddleware(downloadHandler))
	http.HandleFunc("/verify/", corsMiddleware(verifyHandler))
	
	port := ":8076"
	log.Printf("Server running on http://localhost%s", port)
	log.Fatal(http.ListenAndServe(port, nil))
}

// CORS middleware
func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		
		next.ServeHTTP(w, r)
	}
}

func uploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Limit file size
	r.Body = http.MaxBytesReader(w, r.Body, maxFileSize)
	if err := r.ParseMultipartForm(maxFileSize); err != nil {
		http.Error(w, "File too large", http.StatusBadRequest)
		return
	}

	// Get uploaded file
	file, handler, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Invalid file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Generate unique ID
	id := fmt.Sprintf("%x", time.Now().UnixNano())
	filePath := filepath.Join(uploadDir, id)
	
	// Save file to disk
	dst, err := os.Create(filePath)
	if err != nil {
		log.Printf("Failed to create file: %v", err)
		http.Error(w, "Failed to save file", http.StatusInternalServerError)
		return
	}
	defer dst.Close()
	
	if _, err := io.Copy(dst, file); err != nil {
		log.Printf("Failed to copy file: %v", err)
		http.Error(w, "Failed to save file", http.StatusInternalServerError)
		return
	}
	
	// Get form values
	password := r.FormValue("password")
	expiryStr := r.FormValue("expiry")
	
	// Parse expiry time with multiple format support
	var expiry time.Time
	if expiryStr != "" {
		// Try various formats
		formats := []string{
			time.RFC3339,               // "2006-01-02T15:04:05Z07:00"
			"2006-01-02T15:04:05Z",     // "2025-08-15T20:37:00Z"
			"2006-01-02T15:04Z",        // "2025-08-15T20:37Z"
			"2006-01-02T15:04",         // "2025-08-15T20:37"
			"2006-01-02 15:04",         // "2025-08-15 20:37"
		}
		
		var parseErr error
		for _, format := range formats {
			expiry, parseErr = time.Parse(format, expiryStr)
			if parseErr == nil {
				break
			}
		}
		
		if parseErr != nil {
			http.Error(w, "Invalid expiry format. Use YYYY-MM-DDTHH:MM", http.StatusBadRequest)
			return
		}
	} else {
		// Default to 24 hours from now
		expiry = time.Now().Add(24 * time.Hour)
	}
	
	// Hash password if provided
	passwordHash := ""
	if password != "" {
		hash := sha256.Sum256([]byte(password))
		passwordHash = hex.EncodeToString(hash[:])
	}
	
	// Store file metadata
	fileMux.Lock()
	files[id] = FileRecord{
		ID:           id,
		Filename:     handler.Filename,
		PasswordHash: passwordHash,
		Expiry:       expiry,
	}
	fileMux.Unlock()
	
	// Return success response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"id": id})
}

func downloadHandler(w http.ResponseWriter, r *http.Request) {
	// Extract file ID from URL
	id := r.URL.Path[len("/download/"):]
	if id == "" {
		http.Error(w, "Invalid file ID", http.StatusBadRequest)
		return
	}
	
	// Retrieve file metadata
	fileMux.RLock()
	file, exists := files[id]
	fileMux.RUnlock()
	
	if !exists {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}
	
	// Check if file has expired
	if time.Now().After(file.Expiry) {
		http.Error(w, "File has expired", http.StatusGone)
		go removeFile(id)
		return
	}
	
	// Check if password is required
	if file.PasswordHash != "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]bool{"password_required": true})
		return
	}
	
	// Serve the file
	serveFile(w, id, file.Filename)
}

func verifyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract file ID from URL
	id := r.URL.Path[len("/verify/"):]
	if id == "" {
		http.Error(w, "Invalid file ID", http.StatusBadRequest)
		return
	}
	
	// Parse form data
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	password := r.FormValue("password")
	
	// Retrieve file metadata
	fileMux.RLock()
	file, exists := files[id]
	fileMux.RUnlock()
	
	if !exists {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}
	
	// Check if file has expired
	if time.Now().After(file.Expiry) {
		http.Error(w, "File has expired", http.StatusGone)
		go removeFile(id)
		return
	}
	
	// Verify password if required
	if file.PasswordHash != "" {
		hash := sha256.Sum256([]byte(password))
		passwordHash := hex.EncodeToString(hash[:])
		
		if passwordHash != file.PasswordHash {
			http.Error(w, "Invalid password", http.StatusUnauthorized)
			return
		}
	}
	
	// Serve the file
	serveFile(w, id, file.Filename)
}

func serveFile(w http.ResponseWriter, id, filename string) {
	filePath := filepath.Join(uploadDir, id)
	
	file, err := os.Open(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			http.Error(w, "File not found", http.StatusNotFound)
		} else {
			http.Error(w, "Failed to open file", http.StatusInternalServerError)
		}
		return
	}
	defer file.Close()
	
	// Set headers for file download
	w.Header().Set("Content-Disposition", "attachment; filename="+filename)
	w.Header().Set("Content-Type", "application/octet-stream")
	
	// Stream file to client
	if _, err := io.Copy(w, file); err != nil {
		log.Printf("Failed to send file: %v", err)
	}
}

func removeFile(id string) {
	fileMux.Lock()
	defer fileMux.Unlock()
	
	// Remove from memory
	delete(files, id)
	
	// Remove from disk
	filePath := filepath.Join(uploadDir, id)
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
		log.Printf("Failed to remove file: %v", err)
	}
}

func cleanupExpiredFiles() {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()
	
	for range ticker.C {
		fileMux.Lock()
		now := time.Now()
		
		for id, file := range files {
			if now.After(file.Expiry) {
				delete(files, id)
				filePath := filepath.Join(uploadDir, id)
				if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
					log.Printf("Error removing expired file: %v", err)
				}
			}
		}
		fileMux.Unlock()
	}
}