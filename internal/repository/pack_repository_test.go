package repository

import "testing"

func TestFilePackRepository_Load(t *testing.T) {
	repo := NewFilePackRepository("../pack/example")

	p, err := repo.Load("halloween")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if p.Name != "Хэллоуин" {
		t.Errorf("Name = %q, want %q", p.Name, "Хэллоуин")
	}
	if len(p.Rounds) != 1 {
		t.Fatalf("len(Rounds) = %d, want 1", len(p.Rounds))
	}
	if len(p.Rounds[0].Themes) != 2 {
		t.Fatalf("len(Themes) = %d, want 2", len(p.Rounds[0].Themes))
	}
}

func TestFilePackRepository_Load_MissingMedia(t *testing.T) {
	repo := NewFilePackRepository("testdata")

	if _, err := repo.Load("broken"); err == nil {
		t.Fatal("Load() expected error for missing media file, got nil")
	}
}

func TestFilePackRepository_List(t *testing.T) {
	repo := NewFilePackRepository("../pack/example")

	names, err := repo.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	found := false
	for _, n := range names {
		if n == "halloween" {
			found = true
		}
	}
	if !found {
		t.Errorf("List() = %v, want to contain %q", names, "halloween")
	}
}
