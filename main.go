package main

import (
	"log"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"go-echo-notes/handlers"
)

func main() {
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	store := handlers.NewNoteStore()

	e.GET("/notes", store.GetNotes)
	e.POST("/notes", store.CreateNote)
	e.GET("/notes/:id", store.GetNote)
	e.PUT("/notes/:id", store.UpdateNote)
	e.DELETE("/notes/:id", store.DeleteNote)

	log.Fatal(e.Start(":3333"))
}
