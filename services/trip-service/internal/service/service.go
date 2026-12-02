package service

import (
	"context"

	"github.com/prajat/go-uber/services/trip-service/internal/domain"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Service struct {
	repo domain.TripRepository
}

func NewService(repo domain.TripRepository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) CreateTrip(ctx context.Context, fare *domain.RideFareModel) (*domain.TripModel, error) {
	t := &domain.TripModel{
		ID:       primitive.NewObjectID(),
		UserID:   fare.UserID,
		RideFare: fare,
		Status:   "pending",
	}

	return s.repo.CreateTrip(ctx, t)
}
