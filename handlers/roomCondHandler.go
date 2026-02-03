package handlers

import (
	"bookitRoom/services"
	"encoding/json"
	"net/http"
)

type RoomCondHandler interface {
	GetAllRoomCondGet(w http.ResponseWriter, r *http.Request)
}

type roomCondHandler struct {
	roomCondService services.RoomCondService
}

func NewRoomCondHandler(roomCondService services.RoomCondService) RoomCondHandler {
	return &roomCondHandler{roomCondService: roomCondService}
}

func (roomCondHandler *roomCondHandler) GetAllRoomCondGet(w http.ResponseWriter, r *http.Request) {
	roomConds, err := roomCondHandler.roomCondService.GetAllRoomConditionS()
	if err != nil {
		return
	}

	errTwo := json.NewEncoder(w).Encode(&roomConds)
	if errTwo != nil {
		return
	}
}
