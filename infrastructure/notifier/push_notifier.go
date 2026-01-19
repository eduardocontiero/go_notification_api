package notifier

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/eduardocontiero/test03/domain/entity"
	"github.com/eduardocontiero/test03/domain/service"
)

type PushNotifier struct{}

func NewPushNotifier() service.NotificationSender {
	return &PushNotifier{}
}

func (n *PushNotifier) SendNotification(notification *entity.Notification) error {
	time.Sleep(50 * time.Millisecond)

	if rand.Float32() < 0.2 {
		return fmt.Errorf("failed to send push notification")
	}

	fmt.Printf("[PUSH] Enviado para: %s - %s\n", notification.Title, notification.Message)
	return nil
}
