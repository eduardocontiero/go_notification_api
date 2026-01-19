package notifier

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/eduardocontiero/test03/domain/entity"
	"github.com/eduardocontiero/test03/domain/service"
)

type SMSNotifier struct{}

func NewSMSNotifier() service.NotificationSender {
	return &SMSNotifier{}
}

func (n *SMSNotifier) SendNotification(notification *entity.Notification) error {
	time.Sleep(50 * time.Millisecond)

	if rand.Float32() < 0.25 {
		return fmt.Errorf("failed to send SMS")
	}

	fmt.Printf("[SMS] Enviado para: %s - %s\n", notification.Title, notification.Message)
	return nil
}
