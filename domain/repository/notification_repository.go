package repository

import "github.com/eduardocontiero/test03/domain/entity"

type NotificationRepository interface {
	CreateNotification(notification *entity.Notification) error
	GetNotificationByID(id string) (*entity.Notification, error)
	UpdateNotification(notification *entity.Notification) error
}
