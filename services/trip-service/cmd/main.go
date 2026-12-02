package main

import (
	"context"
	"log"
	"time"

	"github.com/prajat/go-uber/services/trip-service/internal/domain"
	"github.com/prajat/go-uber/services/trip-service/internal/infrastructure/repository"
	"github.com/prajat/go-uber/services/trip-service/internal/service"
)

func main() {
	inmemRepo := repository.NewInmemRepository()
	svc := service.NewService(inmemRepo)

	fare := &domain.RideFareModel{
		UserID: "42",
	}

	t, err := svc.CreateTrip(context.Background(), fare)
	if err != nil {
		log.Println(err)
	}

	log.Println(t)

	// keep the program runnin for now
	for {
		time.Sleep(time.Second)
	}
}
