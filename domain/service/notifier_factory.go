package service

import "github.com/eduardocontiero/test03/domain/entity"

type NotifierFactory interface {
	GetNotifier(notificationType entity.NotificationType) NotificationSender
}