package school

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"

	"example.com/school-management/backend/internal/storage"
)

//go:embed demo_seed/*.json
var demoFiles embed.FS

// SeedDemo runs only during single-process server startup, before serving requests.
// It never initializes a database that contains any existing collection data.
func SeedDemo(store *storage.Store, collections []string) (bool, error) {
	for _, name := range collections {
		var raw json.RawMessage
		if err := store.Read(name, &raw); err != nil {
			return false, err
		}
		if !bytes.Equal(bytes.TrimSpace(raw), []byte("[]")) {
			return false, nil
		}
	}
	names := []string{Collection, OperationsCollection, AssessmentCollection}
	payloads := make([]json.RawMessage, len(names))
	for i, name := range names {
		raw, err := demoFiles.ReadFile("demo_seed/" + name + ".json")
		if err != nil {
			return false, err
		}
		if !json.Valid(raw) {
			return false, fmt.Errorf("invalid embedded demo collection %s", name)
		}
		payloads[i] = raw
	}
	directory, err := decode(payloads[0])
	if err != nil {
		return false, err
	}
	if err = validate(directory, nil); err != nil {
		return false, err
	}
	if _, err = decodeOperations(payloads[1]); err != nil {
		return false, err
	}
	if _, err = decodeAssessment(payloads[2]); err != nil {
		return false, err
	}
	for i, name := range names {
		err := store.Update(name, func(raw []byte) (any, error) {
			if !bytes.Equal(bytes.TrimSpace(raw), []byte("[]")) {
				return nil, fmt.Errorf("collection %s is no longer empty", name)
			}
			return payloads[i], nil
		})
		if err != nil {
			// Roll back only the collections this startup successfully seeded.
			for j := i - 1; j >= 0; j-- {
				rollbackErr := store.Update(names[j], func(raw []byte) (any, error) {
					var actual, expected bytes.Buffer
					if json.Compact(&actual, raw) != nil || json.Compact(&expected, payloads[j]) != nil || !bytes.Equal(actual.Bytes(), expected.Bytes()) {
						return nil, fmt.Errorf("demo data changed; refusing rollback of %s", names[j])
					}
					return json.RawMessage("[]"), nil
				})
				if rollbackErr != nil {
					return false, fmt.Errorf("seed failed: %v; rollback failed: %w", err, rollbackErr)
				}
			}
			return false, err
		}
	}
	return true, nil
}
