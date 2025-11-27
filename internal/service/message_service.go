package service

import (
	"andersonzero0/api-chat-secure/internal/model"
	"andersonzero0/api-chat-secure/internal/repository"
	"context"
)

type MessageService interface {
	SendMessage(ctx context.Context, senderID, receiverID, content string) (string, error)
	GetMessage(ctx context.Context, id string) (*model.Message, error)
	GetConversation(ctx context.Context, user1ID, user2ID string, limit int) ([]*model.Message, error)
}

type messageService struct {
	repo repository.MessageRepo
}

func NewMessageService(repo repository.MessageRepo) MessageService {
	return &messageService{
		repo: repo,
	}
}

func (s *messageService) SendMessage(ctx context.Context, senderID, receiverID, content string) (string, error) {
	m := &model.Message{
		SenderID:   senderID,
		ReceiverID: receiverID,
		Content:    content,
	}

	return s.repo.Create(ctx, m)
}

func (s *messageService) GetMessage(ctx context.Context, id string) (*model.Message, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *messageService) GetConversation(ctx context.Context, user1ID, user2ID string, limit int) ([]*model.Message, error) {
	if limit <= 0 {
		limit = 50
	}
	return s.repo.GetConversation(ctx, user1ID, user2ID, limit)
}
