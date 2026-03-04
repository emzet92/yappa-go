package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrVotingAlreadyInProgress = errors.New("voting already in progress")
	ErrParticipantNotInRoom    = errors.New("participant not in room")
	ErrVotingNotActive         = errors.New("voting is not active")
	ErrCannotRevealNow         = errors.New("cannot reveal votes now")
)

// Option[T]
type Option[T any] struct {
	ok bool
	v  T
}

func Some[T any](v T) Option[T] { return Option[T]{ok: true, v: v} }
func None[T any]() Option[T]    { return Option[T]{} }

func (o Option[T]) IsDefined() bool { return o.ok }
func (o Option[T]) Get() (T, bool)  { return o.v, o.ok }

// RoomState
type RoomState uint8

const (
	RoomWaiting RoomState = iota
	RoomVoting
	RoomRevealed
)

// Value objects
type ParticipantId struct{ Value uuid.UUID }
type RoomId struct{ Value uuid.UUID }

func NewParticipantId() ParticipantId { return ParticipantId{Value: uuid.New()} }
func NewRoomId() RoomId               { return RoomId{Value: uuid.New()} }

// Participant
type Participant struct {
	ID          ParticipantId `json:"id"`
	Name        string        `json:"name"`
	IsAdmin     bool          `json:"isAdmin"`
	IsConnected bool          `json:"isConnected"`
}

func NewParticipant(id ParticipantId, name string, isAdmin bool) Participant {
	return Participant{ID: id, Name: name, IsAdmin: isAdmin, IsConnected: true}
}

// Round
type Round struct {
	ID         uuid.UUID         `json:"id"`
	Votes      map[string]string `json:"votes"`
	StartedAt  time.Time         `json:"startedAt"`
	RevealedAt Option[time.Time] `json:"revealedAt"`
}

func NewRound(now time.Time) Round {
	return Round{
		ID:         uuid.New(),
		Votes:      map[string]string{},
		StartedAt:  now,
		RevealedAt: None[time.Time](),
	}
}

func (r Round) SubmitVote(pid ParticipantId, value string) Round {
	newVotes := cloneVotes(r.Votes)
	newVotes[pid.Value.String()] = value
	r.Votes = newVotes
	return r
}

func (r Round) Reveal(now time.Time) Round {
	r.RevealedAt = Some(now)
	return r
}

func (r Round) Results() map[string]int {
	out := make(map[string]int, len(r.Votes))
	for _, v := range r.Votes {
		out[v]++
	}
	return out
}

// Room
type Room struct {
	ID           RoomId                 `json:"id"`
	RoomName     string                 `json:"roomName"`
	State        RoomState              `json:"state"`
	Participants map[string]Participant `json:"participants"`
	CurrentRound Option[Round]          `json:"currentRound"`
}

func (r Room) Join(name string) Room {
	p := NewParticipant(NewParticipantId(), name, false)
	parts := cloneParticipants(r.Participants)
	parts[p.ID.Value.String()] = p
	r.Participants = parts
	return r
}

func (r Room) RemoveParticipant(pid ParticipantId) Room {
	parts := cloneParticipants(r.Participants)
	delete(parts, pid.Value.String())
	r.Participants = parts
	return r
}

func (r Room) StartVoting(now time.Time) (Room, error) {
	switch r.State {
	case RoomWaiting, RoomRevealed:
		round := NewRound(now)
		r.State = RoomVoting
		r.CurrentRound = Some(round)
		return r, nil
	case RoomVoting:
		return Room{}, ErrVotingAlreadyInProgress
	default:
		return Room{}, ErrVotingAlreadyInProgress
	}
}

func (r Room) SubmitVote(pid ParticipantId, value string) (Room, error) {
	round, ok := r.CurrentRound.Get()
	if r.State != RoomVoting || !ok {
		return Room{}, ErrVotingNotActive
	}

	if _, inRoom := r.Participants[pid.Value.String()]; !inRoom {
		return Room{}, ErrParticipantNotInRoom
	}

	updated := round.SubmitVote(pid, value)
	r.CurrentRound = Some(updated)
	return r, nil
}

func (r Room) Reveal(now time.Time) (Room, error) {
	round, ok := r.CurrentRound.Get()
	if r.State != RoomVoting || !ok {
		return Room{}, ErrCannotRevealNow
	}

	revealed := round.Reveal(now)
	r.State = RoomRevealed
	r.CurrentRound = Some(revealed)
	return r, nil
}

func (r Room) Reset() Room {
	r.State = RoomWaiting
	r.CurrentRound = None[Round]()
	return r
}

func (r Room) AllParticipantsVoted() bool {
	round, ok := r.CurrentRound.Get()
	if !ok {
		return false
	}

	for pid := range r.Participants {
		if _, voted := round.Votes[pid]; !voted {
			return false
		}
	}

	return true
}

// Requests / DTO
type CreateRoomRequest struct {
	RoomName  string `json:"roomName"`
	OwnerName string `json:"ownerName"`
}

type JoinRoomRequest struct {
	Name string `json:"name"`
}

type SubmitVoteRequest struct {
	ParticipantId string `json:"participantId"`
	Value         string `json:"value"`
}

func CreateRoom(req CreateRoomRequest) Room {
	owner := NewParticipant(NewParticipantId(), req.OwnerName, true)

	return Room{
		ID:           NewRoomId(),
		RoomName:     req.RoomName,
		State:        RoomWaiting,
		Participants: map[string]Participant{owner.ID.Value.String(): owner},
		CurrentRound: None[Round](),
	}
}

// helpers
func cloneVotes(m map[string]string) map[string]string {
	if m == nil {
		return map[string]string{}
	}

	cp := make(map[string]string, len(m))
	for k, v := range m {
		cp[k] = v
	}
	return cp
}

func cloneParticipants(m map[string]Participant) map[string]Participant {
	if m == nil {
		return map[string]Participant{}
	}

	cp := make(map[string]Participant, len(m))
	for k, v := range m {
		cp[k] = v
	}
	return cp
}
