package storage

import (
	"errors"
	"fmt"
	"os"
	"testing"
	"time"
)

// Régression : pendant une panne de MongoDB, l'écriture réussissait en mémoire et
// la fiche était perdue. Elle doit échouer, avec une erreur reconnaissable.
func TestMongoStorage_WriteFailsWhenUnreachable(t *testing.T) {
	s, err := NewMongoStorage("mongodb://127.0.0.1:1", "offly_test")
	if err != nil {
		t.Fatalf("NewMongoStorage must not wait for the server: %v", err)
	}
	err = s.CreateAbsence(&Absence{ID: "x", UserID: "u", StartDate: time.Now(), EndDate: time.Now()})
	if err == nil || !IsUnavailable(err) {
		t.Fatalf("expected an unavailable error, got %v", err)
	}
}

func TestIsUnavailable_OtherErrors(t *testing.T) {
	for _, err := range []error{nil, ErrNotFound, errors.New("invalid id")} {
		if IsUnavailable(err) {
			t.Errorf("%v must not be reported as unavailable", err)
		}
	}
}

// Requiert un vrai MongoDB :
//
//	docker run -d -p 27018:27017 mongo:9.0
//	OFFLY_TEST_MONGO_URI=mongodb://localhost:27018 go test ./internal/storage/ -run Mongo
func TestMongoStorage_UpdateEventAfterRestart(t *testing.T) {
	uri := os.Getenv("OFFLY_TEST_MONGO_URI")
	if uri == "" {
		t.Skip("OFFLY_TEST_MONGO_URI non défini")
	}
	db := fmt.Sprintf("offly_test_%d", time.Now().UnixNano())
	first, err := NewMongoStorage(uri, db)
	if err != nil {
		t.Fatal(err)
	}
	event := &Event{ID: "uuid-local", Name: "Midi jeux", StartDate: "2026-10-02", EndDate: "2026-10-02"}
	if err := first.CreateEvent(event); err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}

	// Un nouveau client, comme après un redémarrage : la modification échouait,
	// car la copie en mémoire repartait vide.
	second, err := NewMongoStorage(uri, db)
	if err != nil {
		t.Fatal(err)
	}
	event.Name = "Midi jeux de société"
	if err := second.UpdateEvent(event); err != nil {
		t.Fatalf("UpdateEvent: %v", err)
	}
	events, err := second.GetEvents("", "")
	if err != nil || len(events) != 1 || events[0].Name != event.Name {
		t.Fatalf("GetEvents: %+v (%v)", events, err)
	}
	if err := second.UpdateEvent(&Event{ID: "000000000000000000000000"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
