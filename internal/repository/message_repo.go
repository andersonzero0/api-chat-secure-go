package repository

import (
	"andersonzero0/api-chat-secure/internal/model"
	"context"
	"errors"
	"time"

	"github.com/gocql/gocql"
)

type MessageRepo interface {
	Create(ctx context.Context, m *model.Message) (string, error)
	GetByID(ctx context.Context, id string) (*model.Message, error)
	GetConversation(ctx context.Context, user1ID, user2ID string, limit int) ([]*model.Message, error)
}

type cassandraMessageRepo struct {
	session *gocql.Session
}

func NewMessageRepo(session *gocql.Session) MessageRepo {
	return &cassandraMessageRepo{
		session: session,
	}
}

func (r *cassandraMessageRepo) Create(ctx context.Context, m *model.Message) (string, error) {
	id := gocql.TimeUUID()
	m.CreatedAt = time.Now().UTC()

	q := r.session.Query(
		`INSERT INTO messages (id, sender_id, receiver_id, content, created_at) VALUES (?, ?, ?, ?, ?)`,
		id, m.SenderID, m.ReceiverID, m.Content, m.CreatedAt,
	).WithContext(ctx).Consistency(gocql.Quorum)

	if err := q.Exec(); err != nil {
		return "", err
	}

	return id.String(), nil
}

func (r *cassandraMessageRepo) GetByID(ctx context.Context, id string) (*model.Message, error) {
	var m model.Message
	uid, err := gocql.ParseUUID(id)
	if err != nil {
		return nil, err
	}

	q := r.session.Query(
		`SELECT id, sender_id, receiver_id, content, created_at FROM messages WHERE id = ?`,
		uid,
	).WithContext(ctx).Consistency(gocql.One)

	var uuid gocql.UUID
	var senderID, receiverID string
	var createdAt time.Time

	if err := q.Scan(&uuid, &senderID, &receiverID, &m.Content, &createdAt); err != nil {
		if errors.Is(err, gocql.ErrNotFound) {
			return nil, errors.New("not found")
		}
		return nil, err
	}

	m.ID = uuid.String()
	m.SenderID = senderID
	m.ReceiverID = receiverID
	m.CreatedAt = createdAt

	return &m, nil
}

func (r *cassandraMessageRepo) GetConversation(ctx context.Context, user1ID, user2ID string, limit int) ([]*model.Message, error) {
	q := r.session.Query(
		`SELECT id, sender_id, receiver_id, content, created_at FROM messages 
		WHERE (sender_id = ? AND receiver_id = ?) OR (sender_id = ? AND receiver_id = ?)
		ORDER BY created_at DESC LIMIT ?`,
		user1ID, user2ID, user2ID, user1ID, limit,
	).WithContext(ctx).Consistency(gocql.One)

	iter := q.Iter()
	messages := make([]*model.Message, 0)

	var uuid gocql.UUID
	var senderID, receiverID, content string
	var createdAt time.Time

	for iter.Scan(&uuid, &senderID, &receiverID, &content, &createdAt) {
		messages = append(messages, &model.Message{
			ID:         uuid.String(),
			SenderID:   senderID,
			ReceiverID: receiverID,
			Content:    content,
			CreatedAt:  createdAt,
		})
	}

	if err := iter.Close(); err != nil {
		return nil, err
	}

	return messages, nil
}
