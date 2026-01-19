package adapter

import "github.com/go-chi/chi/v5"

type Router struct {
	notificationHandler *NotificationHandler
}

func NewRouter(notificationHandler *NotificationHandler) *Router {
	return &Router{
		notificationHandler: notificationHandler,
	}
}

func (rt *Router) RegisterRoutes(r chi.Router) {
	r.Route("/api", func(r chi.Router) {
		r.Route("/notifications", func(r chi.Router) {
			rt.notificationHandler.RegisterRoutes(r)
		})
	})
}
