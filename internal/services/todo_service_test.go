package services

import (
	"errors"
	"testing"

	"demo-go-rebuild/internal/database"
	"demo-go-rebuild/internal/models"
)

func TestTodoServiceCRUD(t *testing.T) {
	svc := NewTodoService(database.Connect())

	if _, err := svc.Create(&models.CreateTodoRequest{Title: "  "}); !errors.Is(err, ErrEmptyTitle) {
		t.Fatalf("empty title error = %v", err)
	}

	created, err := svc.Create(&models.CreateTodoRequest{Title: " 买牛奶 "})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID != 1 || created.Title != "买牛奶" || created.Done {
		t.Fatalf("created = %+v", created)
	}

	list, err := svc.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatalf("list len = %d", len(list))
	}

	got, err := svc.Get(1)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "买牛奶" {
		t.Fatalf("get title = %s", got.Title)
	}

	title := "买面包"
	done := true
	updated, err := svc.Update(1, &models.UpdateTodoRequest{Title: &title, Done: &done})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Title != "买面包" || !updated.Done {
		t.Fatalf("updated = %+v", updated)
	}

	if _, err := svc.Update(1, &models.UpdateTodoRequest{}); !errors.Is(err, ErrNoFields) {
		t.Fatalf("no fields error = %v", err)
	}
	blank := "  "
	if _, err := svc.Update(1, &models.UpdateTodoRequest{Title: &blank}); !errors.Is(err, ErrEmptyTitle) {
		t.Fatalf("blank title error = %v", err)
	}
	if _, err := svc.Get(9); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing get error = %v", err)
	}

	if err := svc.Delete(1); err != nil {
		t.Fatal(err)
	}
	if err := svc.Delete(1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete error = %v", err)
	}
	list, err = svc.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 0 {
		t.Fatalf("list after delete = %+v", list)
	}
}
