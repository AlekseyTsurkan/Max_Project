package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

var store = NewmemoryStore()

func main() {
	http.HandleFunc("/books", booksHandler)
	http.HandleFunc("/books1/", bookHandler)

	http.ListenAndServe(":8080", nil)
}

func booksHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {

	case http.MethodGet:
		books := store.GetAll()
		json.NewEncoder(w).Encode(books)

	case http.MethodPost:
		var book Book
		err := json.NewDecoder(r.Body).Decode(&book)
		if err != nil {
			http.Error(w, "invalid json", 400)
			return
		}

		result, err := store.Create(book)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(result)

	default:
		http.Error(w, "method not allowed", 405)
	}
}

func bookHandler(w http.ResponseWriter, r *http.Request) {

	id := strings.TrimPrefix(r.URL.Path, "/books/")

	switch r.Method {

	case http.MethodGet:

		book, ok := store.GetByID(id)
		if !ok {
			http.Error(w, "Книга не найдена", 404)
			return
		}

		json.NewEncoder(w).Encode(book)

	case http.MethodPut:

		var book Book
		err := json.NewDecoder(r.Body).Decode(&book)
		if err != nil {
			http.Error(w, "некорректный json", 400)
			return
		}

		result, err := store.Update(id, book)
		if err != nil {
			http.Error(w, err.Error(), 404)
			return
		}

		json.NewEncoder(w).Encode(result)

	case http.MethodDelete:

		ok := store.Deleted(id)
		if !ok {
			http.Error(w, "не нашли книгу", 404)
			return
		}

		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, "метод не найден", 405)
	}
}
