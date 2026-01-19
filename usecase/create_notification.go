package usecase

import (
	"time"

	"github.com/eduardocontiero/test03/domain/entity"
	"github.com/eduardocontiero/test03/domain/repository"
	"github.com/eduardocontiero/test03/domain/service"
	"github.com/google/uuid"
)

type CreateNotificationInput struct {
	Type    string `json:"type"`
	Title   string `json:"title"`
	Message string `json:"message"`
}

type CreateNotificationOutput struct {
	ID string `json:"id"`
}

type CreateNotificationUseCase struct {
	notificationRepository repository.NotificationRepository
	notificationSender     service.NotificationSender
}

func NewCreateNotificationUseCase(notificationRepository repository.NotificationRepository) *CreateNotificationUseCase {
	return &CreateNotificationUseCase{
		notificationRepository: notificationRepository,
	}
}

func (uc *CreateNotificationUseCase) Execute(input CreateNotificationInput) (*CreateNotificationOutput, error) {
	notificationType := entity.NotificationType(input.Type)
	if notificationType != entity.NotificationTypeEmail && notificationType != entity.NotificationTypeSMS && notificationType != entity.NotificationTypePush {
		notificationType = entity.NotificationTypeEmail
	}

	notification := &entity.Notification{
		ID:        uuid.New().String(),
		Type:      notificationType,
		Title:     input.Title,
		Message:   input.Message,
		Status:    entity.NotificationStatusPending,
		CreatedAt: time.Now(),
	}

	if err := uc.notificationRepository.CreateNotification(notification); err != nil {
		return nil, err
	}

	return &CreateNotificationOutput{
		ID: notification.ID,
	}, nil

}
