package service

import (
	"context"
	"time"

	"yappa-go/internal/domain"
	"yappa-go/internal/repository"
)

type RoomService struct {
	repo repository.RoomRepository
}

func NewRoomService(repo repository.RoomRepository) *RoomService {
	return &RoomService{repo: repo}
}

func (s *RoomService) CreateRoom(ctx context.Context, req domain.CreateRoomRequest) (domain.Room, error) {
	room := domain.CreateRoom(req)
	if err := s.repo.Create(ctx, room); err != nil {
		return domain.Room{}, err
	}
	return room, nil
}

func (s *RoomService) GetRoom(ctx context.Context, roomID domain.RoomId) (domain.Room, error) {
	return s.repo.Get(ctx, roomID)
}

func (s *RoomService) JoinRoom(ctx context.Context, roomID domain.RoomId, name string) (domain.Room, error) {
	return s.repo.UpdateFn(ctx, roomID, func(r domain.Room) (domain.Room, error) {
		return r.Join(name), nil
	})
}

func (s *RoomService) StartVoting(ctx context.Context, roomID domain.RoomId, now time.Time) (domain.Room, error) {
	return s.repo.UpdateFn(ctx, roomID, func(r domain.Room) (domain.Room, error) {
		return r.StartVoting(now)
	})
}

func (s *RoomService) SubmitVote(ctx context.Context, roomID domain.RoomId, pid domain.ParticipantId, value string) (domain.Room, error) {
	return s.repo.UpdateFn(ctx, roomID, func(r domain.Room) (domain.Room, error) {
		return r.SubmitVote(pid, value)
	})
}

func (s *RoomService) Reveal(ctx context.Context, roomID domain.RoomId, now time.Time) (domain.Room, error) {
	return s.repo.UpdateFn(ctx, roomID, func(r domain.Room) (domain.Room, error) {
		return r.Reveal(now)
	})
}
