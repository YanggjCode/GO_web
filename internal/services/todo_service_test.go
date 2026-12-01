package services

import (
	"errors"
	"path/filepath"
	"testing"

	"demo-go-rebuild/internal/database"
	"demo-go-rebuild/internal/models"
)

func userID(t *testing.T, store *database.Store, name string) uint {
	t.Helper()
	user, ok, err := store.GetUserByUsername(name)
	if err != nil || !ok {
		t.Fatalf("user %s: ok=%v err=%v", name, ok, err)
	}
	return user.ID
}

func TestTodoServiceCRUD(t *testing.T) {
	store, err := database.Connect(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	svc := NewTodoService(store)
	owner := userID(t, store, "demo")

	if _, err := svc.Create(owner, &models.CreateTodoRequest{Title: "  "}); !errors.Is(err, ErrEmptyTitle) {
		t.Fatalf("empty title error = %v", err)
	}

	created, err := svc.Create(owner, &models.CreateTodoRequest{Title: " 买牛奶 "})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID != 1 || created.Title != "买牛奶" || created.Done {
		t.Fatalf("created = %+v", created)
	}

	list, err := svc.List(owner, models.ListTodosQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatalf("list len = %d", len(list))
	}

	got, err := svc.Get(owner, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "买牛奶" {
		t.Fatalf("get title = %s", got.Title)
	}

	title := "买面包"
	done := true
	updated, err := svc.Update(owner, 1, &models.UpdateTodoRequest{Title: &title, Done: &done})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Title != "买面包" || !updated.Done {
		t.Fatalf("updated = %+v", updated)
	}

	if _, err := svc.Update(owner, 1, &models.UpdateTodoRequest{}); !errors.Is(err, ErrNoFields) {
		t.Fatalf("no fields error = %v", err)
	}
	blank := "  "
	if _, err := svc.Update(owner, 1, &models.UpdateTodoRequest{Title: &blank}); !errors.Is(err, ErrEmptyTitle) {
		t.Fatalf("blank title error = %v", err)
	}
	if _, err := svc.Get(owner, 9); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing get error = %v", err)
	}

	if err := svc.Delete(owner, 1); err != nil {
		t.Fatal(err)
	}
	if err := svc.Delete(owner, 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete error = %v", err)
	}
	list, err = svc.List(owner, models.ListTodosQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 0 {
		t.Fatalf("list after delete = %+v", list)
	}
}

func TestTodoPersistsAcrossReconnect(t *testing.T) {
	path := filepath.Join(t.TempDir(), "demo.db")
	store, err := database.Connect(path)
	if err != nil {
		t.Fatal(err)
	}
	owner := userID(t, store, "demo")
	svc := NewTodoService(store)
	if _, err := svc.Create(owner, &models.CreateTodoRequest{Title: "重启还在"}); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	store, err = database.Connect(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	owner = userID(t, store, "demo")
	list, err := NewTodoService(store).List(owner, models.ListTodosQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Title != "重启还在" {
		t.Fatalf("after reopen = %+v", list)
	}
}

func TestTodoServiceListFilter(t *testing.T) {
	store, err := database.Connect(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	svc := NewTodoService(store)
	owner := userID(t, store, "demo")

	if _, err := svc.Create(owner, &models.CreateTodoRequest{Title: "买牛奶"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(owner, &models.CreateTodoRequest{Title: "买面包"}); err != nil {
		t.Fatal(err)
	}
	done := true
	if _, err := svc.Update(owner, 2, &models.UpdateTodoRequest{Done: &done}); err != nil {
		t.Fatal(err)
	}

	milk, err := svc.List(owner, models.ListTodosQuery{Keyword: "牛奶"})
	if err != nil {
		t.Fatal(err)
	}
	if len(milk) != 1 || milk[0].Title != "买牛奶" {
		t.Fatalf("keyword = %+v", milk)
	}

	finished, err := svc.List(owner, models.ListTodosQuery{Done: &done})
	if err != nil {
		t.Fatal(err)
	}
	if len(finished) != 1 || finished[0].Title != "买面包" {
		t.Fatalf("done true = %+v", finished)
	}

	open := false
	openList, err := svc.List(owner, models.ListTodosQuery{Keyword: "买", Done: &open})
	if err != nil {
		t.Fatal(err)
	}
	if len(openList) != 1 || openList[0].Title != "买牛奶" {
		t.Fatalf("keyword+undone = %+v", openList)
	}
}

func TestTodoServiceOwnerIsolation(t *testing.T) {
	store, err := database.Connect(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	svc := NewTodoService(store)
	demo := userID(t, store, "demo")
	other := userID(t, store, "other")

	mine, err := svc.Create(demo, &models.CreateTodoRequest{Title: "demo的待办"})
	if err != nil {
		t.Fatal(err)
	}
	theirs, err := svc.Create(other, &models.CreateTodoRequest{Title: "other的待办"})
	if err != nil {
		t.Fatal(err)
	}

	demoList, err := svc.List(demo, models.ListTodosQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if len(demoList) != 1 || demoList[0].Title != "demo的待办" {
		t.Fatalf("demo list = %+v", demoList)
	}

	otherList, err := svc.List(other, models.ListTodosQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if len(otherList) != 1 || otherList[0].Title != "other的待办" {
		t.Fatalf("other list = %+v", otherList)
	}

	if _, err := svc.Get(other, mine.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other get demo todo = %v", err)
	}
	if err := svc.Delete(other, mine.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other delete demo todo = %v", err)
	}
	if _, err := svc.Get(demo, theirs.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("demo get other todo = %v", err)
	}
}
