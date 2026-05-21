package repository

import (
	"context"
	"errors"
	"fmt"

	"racktempmonitor/internal/model"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const colUsers = "users"

// UserRepository defines the data-access contract for users.
type UserRepository interface {
	FindByID(ctx context.Context, id string) (*model.User, error)
	FindAll(ctx context.Context) ([]model.User, error)
	FindByIdentifier(ctx context.Context, identifier string) (*model.User, error)
	ExistsByUsername(ctx context.Context, username string) (bool, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	Create(ctx context.Context, user *model.User) error
	Update(ctx context.Context, user *model.User) error
}

type userRepository struct {
	fs *firestore.Client
}

func NewUserRepository(fs *firestore.Client) UserRepository {
	return &userRepository{fs: fs}
}

func (r *userRepository) FindByID(ctx context.Context, id string) (*model.User, error) {
	doc, err := r.fs.Collection(colUsers).Doc(id).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("user repo FindByID: %w", err)
	}
	return docToUser(doc)
}

func (r *userRepository) FindByIdentifier(ctx context.Context, identifier string) (*model.User, error) {
	// Try username first.
	docs, err := r.fs.Collection(colUsers).
		Where("username", "==", identifier).
		Limit(1).
		Documents(ctx).GetAll()
	if err != nil {
		return nil, fmt.Errorf("user repo FindByIdentifier username: %w", err)
	}
	if len(docs) > 0 {
		return docToUser(docs[0])
	}

	// Fall back to email.
	docs, err = r.fs.Collection(colUsers).
		Where("email", "==", identifier).
		Limit(1).
		Documents(ctx).GetAll()
	if err != nil {
		return nil, fmt.Errorf("user repo FindByIdentifier email: %w", err)
	}
	if len(docs) > 0 {
		return docToUser(docs[0])
	}

	return nil, ErrNotFound
}

func (r *userRepository) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	docs, err := r.fs.Collection(colUsers).
		Where("username", "==", username).
		Limit(1).
		Documents(ctx).GetAll()
	if err != nil {
		return false, fmt.Errorf("user repo ExistsByUsername: %w", err)
	}
	return len(docs) > 0, nil
}

func (r *userRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	docs, err := r.fs.Collection(colUsers).
		Where("email", "==", email).
		Limit(1).
		Documents(ctx).GetAll()
	if err != nil {
		return false, fmt.Errorf("user repo ExistsByEmail: %w", err)
	}
	return len(docs) > 0, nil
}

func (r *userRepository) Create(ctx context.Context, user *model.User) error {
	_, err := r.fs.Collection(colUsers).Doc(user.ID).Set(ctx, user)
	if err != nil {
		return fmt.Errorf("user repo Create: %w", err)
	}
	return nil
}

func (r *userRepository) FindAll(ctx context.Context) ([]model.User, error) {
	docs, err := r.fs.Collection(colUsers).OrderBy("createdAt", firestore.Asc).Documents(ctx).GetAll()
	if err != nil {
		return nil, fmt.Errorf("user repo FindAll: %w", err)
	}
	users := make([]model.User, 0, len(docs))
	for _, doc := range docs {
		u, err := docToUser(doc)
		if err != nil {
			return nil, err
		}
		users = append(users, *u)
	}
	return users, nil
}

func (r *userRepository) Update(ctx context.Context, user *model.User) error {
	_, err := r.fs.Collection(colUsers).Doc(user.ID).Set(ctx, user)
	if err != nil {
		return fmt.Errorf("user repo Update: %w", err)
	}
	return nil
}

// ── helpers ───────────────────────────────────────────────────────────────────

func docToUser(doc *firestore.DocumentSnapshot) (*model.User, error) {
	var u model.User
	if err := doc.DataTo(&u); err != nil {
		return nil, fmt.Errorf("user repo docToUser: %w", err)
	}
	u.ID = doc.Ref.ID
	return &u, nil
}

// ErrNotFound is returned when a document does not exist.
var ErrNotFound = errors.New("not found")
