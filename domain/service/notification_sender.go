package service

import "github.com/eduardocontiero/test03/domain/entity"

type NotificationSender interface {
	SendNotification(notification *entity.Notification) error
}
