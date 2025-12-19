package user

import (
	"context"
	"testing"

	"project1/internal/apperr"
)

type fakeRepo struct {
	usersByEmail map[string]struct {
		u    User
		hash string
	}
	usersByID map[int64]*User
	nextID    int64
	createErr error
	getErr    error
}

func (f *fakeRepo) Create(ctx context.Context, u *User, passwordHash string) error {
	if f.createErr != nil {
		return f.createErr
	}
	if f.usersByEmail == nil {
		f.usersByEmail = make(map[string]struct {
			u    User
			hash string
		})
		f.usersByID = make(map[int64]*User)
	}
	f.nextID++
	u.ID = f.nextID
	f.usersByEmail[u.Email] = struct {
		u    User
		hash string
	}{u: *u, hash: passwordHash}
	f.usersByID[u.ID] = u
	return nil
}

func (f *fakeRepo) GetByEmail(ctx context.Context, email string) (*User, string, error) {
	if f.getErr != nil {
		return nil, "", f.getErr
	}
	if f.usersByEmail == nil {
		return nil, "", apperr.New(apperr.CodeNotFound, "not found")
	}
	entry, ok := f.usersByEmail[email]
	if !ok {
		return nil, "", apperr.New(apperr.CodeNotFound, "not found")
	}
	return &entry.u, entry.hash, nil
}

func (f *fakeRepo) GetByID(ctx context.Context, id int64) (*User, error) {
	if f.usersByID == nil {
		return nil, apperr.New(apperr.CodeNotFound, "not found")
	}
	u, ok := f.usersByID[id]
	if !ok {
		return nil, apperr.New(apperr.CodeNotFound, "not found")
	}
	return u, nil
}

func (f *fakeRepo) GetByIDWithHash(ctx context.Context, id int64) (*User, string, error) {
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

func (f *fakeRepo) Update(ctx context.Context, id int64, name, email string) error {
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

func (f *fakeRepo) UpdatePassword(ctx context.Context, id int64, passwordHash string) error {
	if f.usersByID == nil {
		return apperr.New(apperr.CodeNotFound, "not found")
	}
	u, ok := f.usersByID[id]
	if !ok {
		return apperr.New(apperr.CodeNotFound, "not found")
	}
	if entry, ok := f.usersByEmail[u.Email]; ok {
		entry.hash = passwordHash
		f.usersByEmail[u.Email] = entry
	}
	return nil
}

func TestRegister_InvalidInput(t *testing.T) {
	svc := NewService(&fakeRepo{}, nil)

	if _, err := svc.Register(context.Background(), "", "name", "pass"); err == nil {
		t.Fatalf("expected error for empty email, got nil")
	}
}

func TestRegister_Success(t *testing.T) {
	fr := &fakeRepo{}
	svc := NewService(fr, nil)

	u, err := svc.Register(context.Background(), "test@example.com", "Test", "secret")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u.ID == 0 {
		t.Fatalf("expected user ID to be set")
	}
	if u.Email != "test@example.com" {
		t.Fatalf("expected email %s, got %s", "test@example.com", u.Email)
	}
}

func TestLogin_InvalidPassword(t *testing.T) {
	fr := &fakeRepo{}
	svc := NewService(fr, func(ctx context.Context, userID int64, role string) (string, string, error) {
		return "access_token", "refresh_token", nil
	})

	// create user
	if _, err := svc.Register(context.Background(), "test@example.com", "Test", "secret"); err != nil {
		t.Fatalf("register error: %v", err)
	}

	if _, _, _, err := svc.Login(context.Background(), "test@example.com", "wrong"); err == nil {
		t.Fatalf("expected error for wrong password, got nil")
	}
}


