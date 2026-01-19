package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/eduardocontiero/test03/infrastructure/adapter"
	"github.com/eduardocontiero/test03/infrastructure/notifier"
	"github.com/eduardocontiero/test03/infrastructure/repository"
	"github.com/eduardocontiero/test03/usecase"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	notificationRepository := repository.NewInMemoryNotificationRepository()
	notifierFactory := notifier.NewNotifierFactory()

	createNotificationUseCase := usecase.NewCreateNotificationUseCase(notificationRepository)
	sendNotificationUseCase := usecase.NewSendNotificationUseCase(notificationRepository, notifierFactory)

	handler := adapter.NewNotificationHandler(createNotificationUseCase, sendNotificationUseCase)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	handler.RegisterRoutes(r)

	port := ":3000"
	fmt.Println("Server is running on port", port)

	if err := http.ListenAndServe(port, r); err != nil {
		log.Fatal(err)
	}

}
