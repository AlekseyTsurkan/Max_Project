package main

import (
	"errors"
	"sync"
)

type Book struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Autor string `json:"autor"`
	Year  int    `json:"year"`
}

// хранилще книг
type MemoryStore struct {
	mu    sync.RWMutex
	books map[string]Book
}

// аля констркутора хранилища
func NewmemoryStore() *MemoryStore {
	return &MemoryStore{
		books: make(map[string]Book),
	}
}

// метод создания книги
func (s *MemoryStore) Create(book Book) (Book, error) {
	if book.ID == "" {
		return Book{}, errors.New("Ошибка братка все хуйня, пробуй еще")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.books[book.ID]; exists {
		return Book{}, errors.New("Не, нихуя такой айди уже есть, давай меняй")
	}
	s.books[book.ID] = book
	return book, nil
}

// метод плучить все книги
func (s *MemoryStore) GetAll() []Book {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Book, 0, len(s.books))
	for _, book := range s.books {
		result = append(result, book)
	}
	return result
}

// получить книги метод GEtBuyId
func (s *MemoryStore) GetByID(id string) (Book, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	book, ok := s.books[id]
	return book, ok
}

// update обновляем книгу по id

func (s *MemoryStore) Update(id string, book Book) (Book, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.books[id]; !exists {
		return Book{}, errors.New("Книга не найдена, братишка")
	}

	// тут дпжт подсаказал что нужно фиксировать по параметру id, чтобы ключ не сломать
	book.ID = id
	s.books[id] = book
	return book, nil
}

// удалить книгу

func (s *MemoryStore) Deleted(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.books[id]; !exists {
		return false
	}
	delete(s.books, id)
	return true
}
