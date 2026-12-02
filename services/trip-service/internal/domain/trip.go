package domain

import (
	"context"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type TripModel struct {
	ID       primitive.ObjectID
	UserID   string
	Status   string
	RideFare *RideFareModel
}

type TripRepository interface {
	CreateTrip(context.Context, *TripModel) (*TripModel, error)
}

type TripService interface {
	CreateTrip(context.Context, *RideFareModel) (*TripModel, error)
}
