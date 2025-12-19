package user

import (
	"context"
	"testing"

	"project1/internal/apperr"
)

type fakeProfileRepo struct {
	usersByID map[int64]*User
	usersByEmail map[string]struct {
		u    User
		hash string
	}
	nextID int64
	updateErr error
	updatePasswordErr error
}

func (f *fakeProfileRepo) Create(ctx context.Context, u *User, passwordHash string) error {
	if f.usersByID == nil {
		f.usersByID = make(map[int64]*User)
		f.usersByEmail = make(map[string]struct {
			u    User
			hash string
		})
	}
	f.nextID++
	u.ID = f.nextID
	f.usersByID[u.ID] = u
	f.usersByEmail[u.Email] = struct {
		u    User
		hash string
	}{u: *u, hash: passwordHash}
	return nil
}

func (f *fakeProfileRepo) GetByEmail(ctx context.Context, email string) (*User, string, error) {
	if f.usersByEmail == nil {
		return nil, "", apperr.New(apperr.CodeNotFound, "not found")
	}
	entry, ok := f.usersByEmail[email]
	if !ok {
		return nil, "", apperr.New(apperr.CodeNotFound, "not found")
	}
	return &entry.u, entry.hash, nil
}

func (f *fakeProfileRepo) GetByID(ctx context.Context, id int64) (*User, error) {
	if f.usersByID == nil {
		return nil, apperr.New(apperr.CodeNotFound, "not found")
	}
	u, ok := f.usersByID[id]
	if !ok {
		return nil, apperr.New(apperr.CodeNotFound, "not found")
	}
	return u, nil
}

func (f *fakeProfileRepo) GetByIDWithHash(ctx context.Context, id int64) (*User, string, error) {
	if f.usersByID == nil {
		return nil, "", apperr.New(apperr.CodeNotFound, "not found")
	}
	u, ok := f.usersByID[id]
	if !ok {
		return nil, "", apperr.New(apperr.CodeNotFound, "not found")
	}
	entry, _ := f.usersByEmail[u.Email]
	return u, entry.hash, nil
}

func (f *fakeProfileRepo) Update(ctx context.Context, id int64, name, email string) error {
	if f.updateErr != nil {
		return f.updateErr
	}
	if f.usersByID == nil {
		return apperr.New(apperr.CodeNotFound, "not found")
	}
	u, ok := f.usersByID[id]
	if !ok {
		return apperr.New(apperr.CodeNotFound, "not found")
	}
	u.Name = name
	u.Email = email
	return nil
}

func (f *fakeProfileRepo) UpdatePassword(ctx context.Context, id int64, passwordHash string) error {
	if f.updatePasswordErr != nil {
		return f.updatePasswordErr
	}
	if f.usersByID == nil {
		return apperr.New(apperr.CodeNotFound, "not found")
	}
	_, ok := f.usersByID[id]
	if !ok {
		return apperr.New(apperr.CodeNotFound, "not found")
	}
	// Update hash in usersByEmail
	u := f.usersByID[id]
	if entry, ok := f.usersByEmail[u.Email]; ok {
		entry.hash = passwordHash
		f.usersByEmail[u.Email] = entry
	}
	return nil
}

func TestGetProfile_Success(t *testing.T) {
	repo := &fakeProfileRepo{
		usersByID: map[int64]*User{
			1: {ID: 1, Email: "test@example.com", Name: "Test User"},
		},
	}
	svc := NewService(repo, nil)

	u, err := svc.GetProfile(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u.Email != "test@example.com" {
		t.Fatalf("expected email test@example.com, got %s", u.Email)
	}
}

func TestGetProfile_NotFound(t *testing.T) {
	repo := &fakeProfileRepo{}
	svc := NewService(repo, nil)

	_, err := svc.GetProfile(context.Background(), 999)
	if err == nil {
		t.Fatal("expected error for non-existent user")
	}
}

func TestUpdateProfile_Success(t *testing.T) {
	repo := &fakeProfileRepo{
		usersByID: map[int64]*User{
			1: {ID: 1, Email: "old@example.com", Name: "Old Name"},
		},
		usersByEmail: map[string]struct {
			u    User
			hash string
		}{
			"old@example.com": {
				u:    User{ID: 1, Email: "old@example.com", Name: "Old Name"},
				hash: "hash",
			},
		},
	}
	svc := NewService(repo, nil)

	u, err := svc.UpdateProfile(context.Background(), 1, "New Name", "new@example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u.Name != "New Name" {
		t.Fatalf("expected name New Name, got %s", u.Name)
	}
	if u.Email != "new@example.com" {
		t.Fatalf("expected email new@example.com, got %s", u.Email)
	}
}

func TestUpdateProfile_InvalidInput(t *testing.T) {
	repo := &fakeProfileRepo{
		usersByID: map[int64]*User{
			1: {ID: 1, Email: "test@example.com", Name: "Test"},
		},
	}
	svc := NewService(repo, nil)

	// Empty name
	_, err := svc.UpdateProfile(context.Background(), 1, "", "test@example.com")
	if err == nil {
		t.Fatal("expected error for empty name")
	}

	// Empty email
	_, err = svc.UpdateProfile(context.Background(), 1, "Name", "")
	if err == nil {
		t.Fatal("expected error for empty email")
	}
}

func TestChangePassword_Success(t *testing.T) {
	// Create user with hashed password
	repo := &fakeProfileRepo{}
	svc := NewService(repo, nil)

	// Register user first
	u, err := svc.Register(context.Background(), "test@example.com", "Test", "oldpass123")
	if err != nil {
		t.Fatalf("register error: %v", err)
	}

	// Change password
	err = svc.ChangePassword(context.Background(), u.ID, "oldpass123", "newpass123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestChangePassword_InvalidOldPassword(t *testing.T) {
	repo := &fakeProfileRepo{}
	svc := NewService(repo, nil)

	u, err := svc.Register(context.Background(), "test@example.com", "Test", "oldpass123")
	if err != nil {
		t.Fatalf("register error: %v", err)
	}

	err = svc.ChangePassword(context.Background(), u.ID, "wrongpass", "newpass123")
	if err == nil {
		t.Fatal("expected error for wrong old password")
	}
}

func TestChangePassword_ShortPassword(t *testing.T) {
	repo := &fakeProfileRepo{}
	svc := NewService(repo, nil)

	u, err := svc.Register(context.Background(), "test@example.com", "Test", "oldpass123")
	if err != nil {
		t.Fatalf("register error: %v", err)
	}

	err = svc.ChangePassword(context.Background(), u.ID, "oldpass123", "short")
	if err == nil {
		t.Fatal("expected error for short password")
	}
}

