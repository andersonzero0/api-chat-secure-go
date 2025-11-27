package repository

import (
	"andersonzero0/api-chat-secure/internal/model"
	"context"
	"errors"
	"github.com/gocql/gocql"
	"log"
	"time"
)

type UserRepo interface {
	Create(ctx context.Context, u *model.User) (string, error)
	GetByID(ctx context.Context, id string) (*model.User, error)
	GetByUsername(ctx context.Context, username string) (*model.User, error)
}

type cassandraUserRepo struct {
	session           *gocql.Session
	stmtInsert        *gocql.Query
	stmtSelectByID    *gocql.Query
	stmtSelectByEmail *gocql.Query
}

func NewUserRepo(session *gocql.Session) UserRepo {
	return &cassandraUserRepo{
		session: session,
	}
}

func (r *cassandraUserRepo) Create(ctx context.Context, u *model.User) (string, error) {
	id := gocql.TimeUUID()
	u.CreatedAt = time.Now().UTC()

	q := r.session.Query(
		`INSERT INTO users_by_id (id, username, password, public_key, created_at) VALUES (?, ?, ?, ?, ?)`,
		id, u.Username, u.Password, u.PublicKey, u.CreatedAt,
	).WithContext(ctx).Consistency(gocql.Quorum)

	if err := q.Exec(); err != nil {
		return "", err
	}

	q2 := r.session.Query(
		`INSERT INTO users_by_username (username, id) VALUES (?, ?)`,
		u.Username, id,
	).WithContext(ctx).Consistency(gocql.Quorum)

	if err := q2.Exec(); err != nil {
		return "", err
	}

	return id.String(), nil
}

func (r *cassandraUserRepo) GetByID(ctx context.Context, id string) (*model.User, error) {
	var u model.User
	uid, err := gocql.ParseUUID(id)
	log.Default().Println("Parsed UUID:", uid)
	if err != nil {
		return nil, err
	}
	q := r.session.Query(`SELECT id, username, public_key, created_at FROM users_by_id WHERE id = ?`, uid).
		WithContext(ctx).Consistency(gocql.One)

	var createdAt time.Time
	var uuid gocql.UUID
	if err := q.Scan(&uuid, &u.Username, &u.PublicKey, &createdAt); err != nil {
		if errors.Is(err, gocql.ErrNotFound) {
			return nil, errors.New("not found")
		}
		return nil, err
	}
	u.ID = uuid.String()
	u.CreatedAt = createdAt
	return &u, nil
}

func (r *cassandraUserRepo) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	var uuid gocql.UUID

	q1 := r.session.Query(`SELECT id FROM users_by_username WHERE username = ?`, username).
		WithContext(ctx).Consistency(gocql.One)

	if err := q1.Scan(&uuid); err != nil {
		if errors.Is(err, gocql.ErrNotFound) {
			return nil, errors.New("not found")
		}
		return nil, err
	}

	var u model.User
	var createdAt time.Time

	q2 := r.session.Query(`SELECT id, username, public_key, password, created_at FROM users_by_id WHERE id = ?`, uuid).
		WithContext(ctx).Consistency(gocql.One)

	if err := q2.Scan(&uuid, &u.Username, &u.PublicKey, &u.Password, &createdAt); err != nil {
		if errors.Is(err, gocql.ErrNotFound) {
			return nil, errors.New("not found")
		}
		return nil, err
	}

	u.ID = uuid.String()
	u.CreatedAt = createdAt
	return &u, nil
}
