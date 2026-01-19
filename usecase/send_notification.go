package usecase

import (
	"fmt"
	"time"

	"github.com/eduardocontiero/test03/domain/entity"
	"github.com/eduardocontiero/test03/domain/repository"
	"github.com/eduardocontiero/test03/domain/service"
)

type SendNotificationInput struct {
	NotificationID string `json:"notification_id"`
}

type SendNotificationOutput struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type SendNotificationUseCase struct {
	notificationRepository repository.NotificationRepository
	notifierFactory        service.NotifierFactory
}

func NewSendNotificationUseCase(notificationRepository repository.NotificationRepository, notifierFactory service.NotifierFactory) *SendNotificationUseCase {
	return &SendNotificationUseCase{
		notificationRepository: notificationRepository,
		notifierFactory:        notifierFactory,
	}
}

func (uc *SendNotificationUseCase) Execute(input SendNotificationInput) (*SendNotificationOutput, error) {
	notification, err := uc.notificationRepository.GetNotificationByID(input.NotificationID)
	if err != nil {
		return nil, fmt.Errorf("notification not found: %w", err)
	}

	notifier := uc.notifierFactory.GetNotifier(notification.Type)

	maxRetries := 3
	backoffDuration := 100 * time.Millisecond

	for attemp := 1; attemp <= maxRetries; attemp++ {
		err := notifier.SendNotification(notification)
		if err == nil {
			notification.Status = entity.NotificationStatusSent
			uc.notificationRepository.UpdateNotification(notification)

			return &SendNotificationOutput{
				Success: true,
				Message: fmt.Sprintf("Notification sent successfully on attempt %d", attemp),
			}, nil
		}

		if attemp < maxRetries {
			time.Sleep(backoffDuration)
			backoffDuration *= 2
		}

	}

	notification.Status = entity.NotificationStatusFailed
	uc.notificationRepository.UpdateNotification(notification)

	return &SendNotificationOutput{
		Success: false,
		Message: fmt.Sprintf("Notification failed after %d attempts", maxRetries),
	}, nil
}
