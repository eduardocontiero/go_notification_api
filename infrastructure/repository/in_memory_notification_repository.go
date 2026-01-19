package repository

import (
	"errors"
	"sync"

	"github.com/eduardocontiero/test03/domain/entity"
)

type InMemoryNotificationRepository struct {
	notifications map[string]*entity.Notification
	mu            sync.RWMutex
}

func NewInMemoryNotificationRepository() *InMemoryNotificationRepository {
	return &InMemoryNotificationRepository{
		notifications: make(map[string]*entity.Notification),
	}
}

func (r *InMemoryNotificationRepository) CreateNotification(notification *entity.Notification) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.notifications[notification.ID] = notification

	return nil
}

func (r *InMemoryNotificationRepository) GetNotificationByID(id string) (*entity.Notification, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	notification, exists := r.notifications[id]
	if !exists {
		return nil, errors.New("notification not found")
	}

	return notification, nil
}

func (r *InMemoryNotificationRepository) UpdateNotification(notification *entity.Notification) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.notifications[notification.ID]; !exists {
		return errors.New("notification not found")
	}

	r.notifications[notification.ID] = notification
	return nil
}
