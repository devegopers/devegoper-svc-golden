package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCloneRepositoryUsesModelNameCase(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	destination := filepath.Join(root, "destination")

	if err := os.MkdirAll(filepath.Join(source, "internal/domain/models"), 0o755); err != nil {
		t.Fatal(err)
	}
	model := `package models

type Faq struct{}

func NewFaq() Faq { return Faq{} }

var faqs []Faq
`
	modelPath := filepath.Join(source, "internal/domain/models/model.go")
	if err := os.WriteFile(modelPath, []byte(model), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := cloneRepository(source, destination, "devegoper-svc-ticket", "ticket", "tickets"); err != nil {
		t.Fatal(err)
	}

	cloned, err := os.ReadFile(filepath.Join(destination, "internal/domain/models/model.go"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(cloned)
	want := `package models

type Ticket struct{}

func NewTicket() Ticket { return Ticket{} }

var tickets []Ticket
`
	if got != want {
		t.Fatalf("unexpected cloned model:\n%s", got)
	}
}
