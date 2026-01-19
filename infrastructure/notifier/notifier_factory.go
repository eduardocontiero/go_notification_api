package notifier

import (
	"github.com/eduardocontiero/test03/domain/entity"
	"github.com/eduardocontiero/test03/domain/service"
)

type NotifierFactory struct {
	emailNotifier service.NotificationSender
	smsNotifier   service.NotificationSender
	pushNotifier  service.NotificationSender
}

func NewNotifierFactory() *NotifierFactory {
	return &NotifierFactory{
		emailNotifier: NewEmailNotifier(),
		smsNotifier:   NewSMSNotifier(),
		pushNotifier:  NewPushNotifier(),
	}
}

func (f *NotifierFactory) GetNotifier(notificationType entity.NotificationType) service.NotificationSender {
	switch notificationType {
	case entity.NotificationTypeEmail:
		return f.emailNotifier
	case entity.NotificationTypeSMS:
		return f.smsNotifier
	case entity.NotificationTypePush:
		return f.pushNotifier
	default:
		return f.emailNotifier
	}
}
