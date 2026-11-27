// Run from the backend directory: go run ./cmd/storage-demo
// This tests a safe JSON write; it does not create real student accounts.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"example.com/school-management/backend/internal/storage"
)

type DemoNote struct {
	ID      string `json:"id"`
	Message string `json:"message"`
}

func main() {
	dir := os.Getenv("DATA_DIR")
	if dir == "" {
		dir = "data"
	}
	store, err := storage.New(dir)
	if err != nil {
		log.Fatal(err)
	}
	if err := store.EnsureCollection("demo_notes"); err != nil {
		log.Fatal(err)
	}

	err = store.Update("demo_notes", func(existing []byte) (any, error) {
		var notes []DemoNote
		if err := json.Unmarshal(existing, &notes); err != nil {
			return nil, err
		}
		for _, n := range notes {
			if n.ID == "NOTE001" {
				return notes, nil
			}
		}
		notes = append(notes, DemoNote{
			ID:      "NOTE001",
			Message: "JSON storage is working!",
		})
		return notes, nil
	})
	if err != nil {
		log.Fatal(err)
	}

	var notes []DemoNote
	if err := store.Read("demo_notes", &notes); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Saved and read %d note(s) in %s/demo_notes.json\n", len(notes), dir)
	fmt.Println("You can restart the Go server; the note remains in its JSON file.")
}
