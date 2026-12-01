package handlers

import (
	"net/http"
	"strconv"
	"sync"

	"github.com/labstack/echo/v4"
)

// Note is one note entry.
type Note struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Pinned  bool   `json:"pinned"`
}

// NoteStore keeps notes in memory.
type NoteStore struct {
	mu     sync.Mutex
	notes  map[int]Note
	nextID int
}

func NewNoteStore() *NoteStore {
	return &NoteStore{
		notes:  make(map[int]Note),
		nextID: 1,
	}
}

// CreateNote handles POST /notes
func (s *NoteStore) CreateNote(c echo.Context) error {
	var in Note
	if err := c.Bind(&in); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid body"})
	}

	s.mu.Lock()
	in.ID = s.nextID
	s.nextID++
	s.notes[in.ID] = in
	s.mu.Unlock()

	return c.JSON(http.StatusCreated, in)
}

// GetNotes handles GET /notes
func (s *NoteStore) GetNotes(c echo.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	list := make([]Note, 0, len(s.notes))
	for _, n := range s.notes {
		list = append(list, n)
	}
	return c.JSON(http.StatusOK, list)
}

// GetNote handles GET /notes/:id
func (s *NoteStore) GetNote(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid id"})
	}

	s.mu.Lock()
	note, ok := s.notes[id]
	s.mu.Unlock()

	if !ok {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "not found"})
	}
	return c.JSON(http.StatusOK, note)
}

// UpdateNote handles PUT /notes/:id
func (s *NoteStore) UpdateNote(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid id"})
	}

	var in Note
	if err := c.Bind(&in); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid body"})
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.notes[id]; !ok {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "not found"})
	}
	in.ID = id
	s.notes[id] = in
	return c.JSON(http.StatusOK, in)
}

// DeleteNote handles DELETE /notes/:id
func (s *NoteStore) DeleteNote(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid id"})
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.notes[id]; !ok {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "not found"})
	}
	delete(s.notes, id)
	return c.NoContent(http.StatusNoContent)
}
