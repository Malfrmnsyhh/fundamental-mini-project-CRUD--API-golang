package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// Book adalah model data yang kita simpan in-memory
type Book struct {
	ID     int    `json:"id"`
	Title  string `json:"judul"`
	Author string `json:"penulis"`
	Price  int    `json:"harga"` // harga dalam satuan integer (misal: rupiah)
}

// storage in-memory (slice) + mutex untuk safety concurrent
var (
	books  = make([]Book, 0)
	mutex  sync.RWMutex
	nextID = 1
)

func main() {
	// seed data awal
	seedData()

	http.HandleFunc("/books", booksHandler)   // GET list, POST create
	http.HandleFunc("/books/", bookHandler)   // GET single, PUT update, DELETE delete

	fmt.Println("Server berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

/*
	Handler untuk route /books
	- GET  /books       -> list semua buku
	- POST /books       -> buat buku baru
*/
func booksHandler(w http.ResponseWriter, r *http.Request) {
	setJSONHeader(w)

	switch r.Method {
	case http.MethodGet:
		getBooks(w, r)
	case http.MethodPost:
		createBook(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

/*
	Handler untuk route /books/{id}
	- GET    /books/{id} -> ambil satu buku
	- PUT    /books/{id} -> update buku
	- DELETE /books/{id} -> hapus buku
*/
func bookHandler(w http.ResponseWriter, r *http.Request) {
	setJSONHeader(w)

	// ambil id dari path
	idStr := strings.TrimPrefix(r.URL.Path, "/books/")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid book ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		getBookByID(w, r, id)
	case http.MethodPut:
		updateBookByID(w, r, id)
	case http.MethodDelete:
		deleteBookByID(w, r, id)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

/* --------- Handlers Implementation --------- */

func getBooks(w http.ResponseWriter, r *http.Request) {
	mutex.RLock()
	defer mutex.RUnlock()
	respondJSON(w, http.StatusOK, books)
}

func createBook(w http.ResponseWriter, r *http.Request) {
	var b Book
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}
	// simple validation
	if strings.TrimSpace(b.Title) == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}
	if b.Price < 0 {
		http.Error(w, "price must be >= 0", http.StatusBadRequest)
		return
	}

	// assign ID and store
	mutex.Lock()
	b.ID = nextID
	nextID++
	books = append(books, b)
	mutex.Unlock()

	respondJSON(w, http.StatusCreated, b)
}

func getBookByID(w http.ResponseWriter, r *http.Request, id int) {
	mutex.RLock()
	defer mutex.RUnlock()
	idx := findBookIndexByID(id)
	if idx == -1 {
		http.Error(w, "book not found", http.StatusNotFound)
		return
	}
	respondJSON(w, http.StatusOK, books[idx])
}

func updateBookByID(w http.ResponseWriter, r *http.Request, id int) {
	var payload Book
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}
	// validation minimal
	if strings.TrimSpace(payload.Title) == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}
	if payload.Price < 0 {
		http.Error(w, "price must be >= 0", http.StatusBadRequest)
		return
	}

	mutex.Lock()
	defer mutex.Unlock()
	idx := findBookIndexByID(id)
	if idx == -1 {
		http.Error(w, "book not found", http.StatusNotFound)
		return
	}
	// update fields (preserve ID)
	books[idx].Title = payload.Title
	books[idx].Author = payload.Author
	books[idx].Price = payload.Price

	respondJSON(w, http.StatusOK, books[idx])
}

func deleteBookByID(w http.ResponseWriter, r *http.Request, id int) {
	mutex.Lock()
	defer mutex.Unlock()
	idx := findBookIndexByID(id)
	if idx == -1 {
		http.Error(w, "book not found", http.StatusNotFound)
		return
	}
	// remove element dari slice
	books = append(books[:idx], books[idx+1:]...)
	w.WriteHeader(http.StatusNoContent) // 204 No Content
}

/* --------- Helpers --------- */

func setJSONHeader(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		// kalau terjadi error encode, log supaya kita tau
		log.Println("failed to encode json:", err)
	}
}

func findBookIndexByID(id int) int {
	for i := range books {
		if books[i].ID == id {
			return i
		}
	}
	return -1
}

func seedData() {
	mutex.Lock()
	defer mutex.Unlock()
	books = []Book{
		{ID: 1, Title: "Belajar Go", Author: "Akmal", Price: 25000},
		{ID: 2, Title: "Mastering Concurrency", Author: "Senja", Price: 45000},
	}
	nextID = 3
}
