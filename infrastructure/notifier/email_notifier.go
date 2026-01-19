package notifier

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/eduardocontiero/test03/domain/entity"
	"github.com/eduardocontiero/test03/domain/service"
)

type EmailNotifier struct{}

func NewEmailNotifier() service.NotificationSender {
	return &EmailNotifier{}
}

func (n *EmailNotifier) SendNotification(notification *entity.Notification) error {
	time.Sleep(50 * time.Millisecond)

	if rand.Float32() < 0.3 {
		return fmt.Errorf("failed to send email")
	}

	fmt.Printf("[EMAIL] Enviado para: %s - %s\n", notification.Title, notification.Message)
	return nil

}
