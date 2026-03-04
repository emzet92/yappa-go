package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCreateRoom(t *testing.T) {
	req := CreateRoomRequest{
		RoomName:  "Planning Poker",
		OwnerName: "Mati",
	}

	room := CreateRoom(req)

	assert.Equal(t, "Planning Poker", room.RoomName)
	assert.Equal(t, RoomWaiting, room.State)
	assert.Len(t, room.Participants, 1)
	assert.False(t, room.CurrentRound.IsDefined())

}

func TestJoinRoom(t *testing.T) {
	req := CreateRoomRequest{
		RoomName:  "Test",
		OwnerName: "Owner",
	}

	room := CreateRoom(req)

	room = room.Join("Alice")

	assert.Len(t, room.Participants, 2)

}

func TestStartVoting(t *testing.T) {
	req := CreateRoomRequest{
		RoomName:  "Test",
		OwnerName: "Owner",
	}

	room := CreateRoom(req)

	room, err := room.StartVoting(time.Now())

	assert.NoError(t, err)
	assert.Equal(t, RoomVoting, room.State)

	_, ok := room.CurrentRound.Get()
	assert.True(t, ok)

}

func TestSubmitVote(t *testing.T) {
	req := CreateRoomRequest{
		RoomName:  "Test",
		OwnerName: "Owner",
	}

	room := CreateRoom(req)
	room = room.Join("Alice")

	room, _ = room.StartVoting(time.Now())

	var participantId ParticipantId
	for id := range room.Participants {
		participantId = id
		break
	}

	room, err := room.SubmitVote(participantId, "5")

	assert.NoError(t, err)

	round, ok := room.CurrentRound.Get()
	assert.True(t, ok)
	assert.Len(t, round.Votes, 1)

}

func TestRevealVotes(t *testing.T) {
	req := CreateRoomRequest{
		RoomName:  "Test",
		OwnerName: "Owner",
	}

	room := CreateRoom(req)

	room, _ = room.StartVoting(time.Now())

	room, err := room.Reveal(time.Now())

	assert.NoError(t, err)
	assert.Equal(t, RoomRevealed, room.State)

}
