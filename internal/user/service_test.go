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
	}
	u.ID = int64(len(f.usersByEmail) + 1)
	f.usersByEmail[u.Email] = struct {
		u    User
		hash string
	}{u: *u, hash: passwordHash}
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
	svc := NewService(fr, func(userID int64) (string, error) {
		return "token", nil
	})

	// create user
	if _, err := svc.Register(context.Background(), "test@example.com", "Test", "secret"); err != nil {
		t.Fatalf("register error: %v", err)
	}

	if _, _, err := svc.Login(context.Background(), "test@example.com", "wrong"); err == nil {
		t.Fatalf("expected error for wrong password, got nil")
	}
}


