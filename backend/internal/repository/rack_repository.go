package repository

import (
	"context"
	"fmt"

	"racktempmonitor/internal/model"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const colRacks = "racks"

// RackRepository defines the data-access contract for racks.
type RackRepository interface {
	FindAll(ctx context.Context, rackStatus, zone string) ([]model.Rack, error)
	FindByID(ctx context.Context, id string) (*model.Rack, error)
	FindByAPIKeyHash(ctx context.Context, hash string) (*model.Rack, error)
	Create(ctx context.Context, rack *model.Rack) error
	Update(ctx context.Context, rack *model.Rack) error
	Delete(ctx context.Context, id string) error
}

type rackRepository struct {
	fs *firestore.Client
}

func NewRackRepository(fs *firestore.Client) RackRepository {
	return &rackRepository{fs: fs}
}

func (r *rackRepository) FindAll(ctx context.Context, rackStatus, zone string) ([]model.Rack, error) {
	query := r.fs.Collection(colRacks).Query
	if rackStatus != "" {
		query = query.Where("status", "==", rackStatus)
	}
	if zone != "" {
		query = query.Where("zone", "==", zone)
	}

	docs, err := query.Documents(ctx).GetAll()
	if err != nil {
		return nil, fmt.Errorf("rack repo FindAll: %w", err)
	}

	racks := make([]model.Rack, 0, len(docs))
	for _, doc := range docs {
		rack, err := docToRack(doc)
		if err != nil {
			return nil, err
		}
		racks = append(racks, *rack)
	}
	return racks, nil
}

func (r *rackRepository) FindByID(ctx context.Context, id string) (*model.Rack, error) {
	doc, err := r.fs.Collection(colRacks).Doc(id).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("rack repo FindByID: %w", err)
	}
	return docToRack(doc)
}

func (r *rackRepository) FindByAPIKeyHash(ctx context.Context, hash string) (*model.Rack, error) {
	docs, err := r.fs.Collection(colRacks).
		Where("apiKeyHash", "==", hash).
		Limit(1).
		Documents(ctx).GetAll()
	if err != nil {
		return nil, fmt.Errorf("rack repo FindByAPIKeyHash: %w", err)
	}
	if len(docs) == 0 {
		return nil, ErrNotFound
	}
	return docToRack(docs[0])
}

func (r *rackRepository) Create(ctx context.Context, rack *model.Rack) error {
	_, err := r.fs.Collection(colRacks).Doc(rack.ID).Set(ctx, rack)
	if err != nil {
		return fmt.Errorf("rack repo Create: %w", err)
	}
	return nil
}

func (r *rackRepository) Update(ctx context.Context, rack *model.Rack) error {
	_, err := r.fs.Collection(colRacks).Doc(rack.ID).Set(ctx, rack)
	if err != nil {
		return fmt.Errorf("rack repo Update: %w", err)
	}
	return nil
}

func (r *rackRepository) Delete(ctx context.Context, id string) error {
	_, err := r.fs.Collection(colRacks).Doc(id).Delete(ctx)
	if err != nil {
		return fmt.Errorf("rack repo Delete: %w", err)
	}
	return nil
}

func docToRack(doc *firestore.DocumentSnapshot) (*model.Rack, error) {
	var rack model.Rack
	if err := doc.DataTo(&rack); err != nil {
		return nil, fmt.Errorf("rack repo docToRack: %w", err)
	}
	rack.ID = doc.Ref.ID
	return &rack, nil
}
