package repository

import (
	"context"
	"errors"
	"sync"

	"yappa-go/internal/domain"
)

var (
	ErrRoomNotFound      = errors.New("room not found")
	ErrRoomAlreadyExists = errors.New("room already exists")
)

type RoomRepository interface {
	Create(ctx context.Context, room domain.Room) error
	Get(ctx context.Context, id domain.RoomId) (domain.Room, error)
	Upsert(ctx context.Context, room domain.Room) error
	Delete(ctx context.Context, id domain.RoomId) error
	List(ctx context.Context) ([]domain.Room, error)

	UpdateFn(ctx context.Context, id domain.RoomId, fn func(domain.Room) (domain.Room, error)) (domain.Room, error)
}

type InMemoryRoomRepo struct {
	mu    sync.RWMutex
	rooms map[domain.RoomId]domain.Room
}

func NewInMemoryRoomRepo() *InMemoryRoomRepo {
	return &InMemoryRoomRepo{rooms: make(map[domain.RoomId]domain.Room)}
}

func (r *InMemoryRoomRepo) Create(ctx context.Context, room domain.Room) error {
	_ = ctx
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.rooms[room.ID]; exists {
		return ErrRoomAlreadyExists
	}
	r.rooms[room.ID] = room
	return nil
}

func (r *InMemoryRoomRepo) Get(ctx context.Context, id domain.RoomId) (domain.Room, error) {
	_ = ctx
	r.mu.RLock()
	defer r.mu.RUnlock()

	room, ok := r.rooms[id]
	if !ok {
		return domain.Room{}, ErrRoomNotFound
	}
	return room, nil
}

func (r *InMemoryRoomRepo) Upsert(ctx context.Context, room domain.Room) error {
	_ = ctx
	r.mu.Lock()
	defer r.mu.Unlock()

	r.rooms[room.ID] = room
	return nil
}

func (r *InMemoryRoomRepo) Delete(ctx context.Context, id domain.RoomId) error {
	_ = ctx
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.rooms[id]; !ok {
		return ErrRoomNotFound
	}
	delete(r.rooms, id)
	return nil
}

func (r *InMemoryRoomRepo) List(ctx context.Context) ([]domain.Room, error) {
	_ = ctx
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]domain.Room, 0, len(r.rooms))
	for _, room := range r.rooms {
		out = append(out, room)
	}
	return out, nil
}

func (r *InMemoryRoomRepo) UpdateFn(ctx context.Context, id domain.RoomId, fn func(domain.Room) (domain.Room, error)) (domain.Room, error) {
	_ = ctx
	r.mu.Lock()
	defer r.mu.Unlock()

	current, ok := r.rooms[id]
	if !ok {
		return domain.Room{}, ErrRoomNotFound
	}

	updated, err := fn(current)
	if err != nil {
		return domain.Room{}, err
	}
	if updated.ID != id {
		return domain.Room{}, errors.New("update attempted to change room id")
	}

	r.rooms[id] = updated
	return updated, nil
}
