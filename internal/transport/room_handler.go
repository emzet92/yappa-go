package transport

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"yappa-go/internal/domain"
	"yappa-go/internal/service"

	"github.com/go-chi/chi/v5/middleware"
)

type RoomHandler struct {
	svc *service.RoomService
}

func NewRoomHandler(svc *service.RoomService) *RoomHandler {
	return &RoomHandler{svc: svc}
}

func (h *RoomHandler) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)

	r.Route("/api", func(r chi.Router) {
		r.Post("/rooms", h.createRoom)
		r.Get("/rooms/{roomId}", h.getRoom)
		r.Post("/rooms/{roomId}/join", h.joinRoom)
		r.Post("/rooms/{roomId}/start", h.startVoting)
		r.Post("/rooms/{roomId}/vote", h.submitVote)
		r.Post("/rooms/{roomId}/reveal", h.reveal)
	})

	fs := http.FileServer(http.Dir("./web"))
	r.Handle("/*", fs)

	return r
}

func (h *RoomHandler) createRoom(w http.ResponseWriter, r *http.Request) {
	fmt.Println("CREATE ROOM CALLED")

	var req domain.CreateRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		fmt.Println("JSON ERROR:", err)
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	fmt.Println("REQ:", req)

	room, err := h.svc.CreateRoom(r.Context(), req)
	if err != nil {
		fmt.Println("SERVICE ERROR:", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	fmt.Println("ROOM CREATED:", room)

	writeJSON(w, room, http.StatusCreated)
}

func (h *RoomHandler) getRoom(w http.ResponseWriter, r *http.Request) {
	roomID, ok := parseRoomID(w, chi.URLParam(r, "roomId"))
	if !ok {
		return
	}

	room, err := h.svc.GetRoom(r.Context(), roomID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	writeJSON(w, room, http.StatusOK)
}

func (h *RoomHandler) joinRoom(w http.ResponseWriter, r *http.Request) {
	roomID, ok := parseRoomID(w, chi.URLParam(r, "roomId"))
	if !ok {
		return
	}

	var req domain.JoinRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		http.Error(w, "invalid json/name", http.StatusBadRequest)
		return
	}

	room, err := h.svc.JoinRoom(r.Context(), roomID, req.Name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, room, http.StatusOK)
}

func (h *RoomHandler) startVoting(w http.ResponseWriter, r *http.Request) {
	roomID, ok := parseRoomID(w, chi.URLParam(r, "roomId"))
	if !ok {
		return
	}

	room, err := h.svc.StartVoting(r.Context(), roomID, time.Now())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, room, http.StatusOK)
}

func (h *RoomHandler) submitVote(w http.ResponseWriter, r *http.Request) {
	roomID, ok := parseRoomID(w, chi.URLParam(r, "roomId"))
	if !ok {
		return
	}

	var req domain.SubmitVoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ParticipantId == "" {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	u, err := uuid.Parse(req.ParticipantId)
	if err != nil {
		http.Error(w, "invalid participantId", http.StatusBadRequest)
		return
	}

	room, err := h.svc.SubmitVote(
		r.Context(),
		roomID,
		domain.ParticipantId{Value: u},
		req.Value,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeJSON(w, room, http.StatusOK)
}

func (h *RoomHandler) reveal(w http.ResponseWriter, r *http.Request) {
	roomID, ok := parseRoomID(w, chi.URLParam(r, "roomId"))
	if !ok {
		return
	}

	room, err := h.svc.Reveal(r.Context(), roomID, time.Now())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, room, http.StatusOK)
}

func parseRoomID(w http.ResponseWriter, raw string) (domain.RoomId, bool) {
	u, err := uuid.Parse(raw)
	if err != nil {
		http.Error(w, "invalid roomId", http.StatusBadRequest)
		return domain.RoomId{}, false
	}
	return domain.RoomId{Value: u}, true
}

func writeJSON(w http.ResponseWriter, v any, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	err := json.NewEncoder(w).Encode(v)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
