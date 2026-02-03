package handlers

import (
	"bookitRoom/entities"
	"bookitRoom/services"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type RoomTypeHandler interface {
	AddRoomTypePost(w http.ResponseWriter, r *http.Request)
	DeleteRoomTypeDelete(w http.ResponseWriter, r *http.Request)
	GetAllRoomTypeGet(w http.ResponseWriter, r *http.Request)
	UpdateRoomTypePatch(w http.ResponseWriter, r *http.Request)
}

type roomTypeHandler struct {
	roomTypeService services.RoomTypeService
}

func NewRoomTypeHandler(roomTypeService services.RoomTypeService) RoomTypeHandler {
	return &roomTypeHandler{roomTypeService: roomTypeService}
}

func (roomTypeHandler *roomTypeHandler) AddRoomTypePost(w http.ResponseWriter, r *http.Request) {
	var roomType entities.RoomType
	err := json.NewDecoder(r.Body).Decode(&roomType)
	if err != nil {
		return
	}

	errTwo := roomTypeHandler.roomTypeService.AddRoomTypeS(roomType)
	if errTwo != nil {
		return
	}
}

func (roomTypeHandler *roomTypeHandler) DeleteRoomTypeDelete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	strId := vars["type_id"]

	id, err := strconv.Atoi(strId)
	if err != nil {
		return
	}

	errTwo := roomTypeHandler.roomTypeService.DeleteRoomTypeS(id)
	if errTwo != nil {
		return
	}
}

func (roomTypeHandler *roomTypeHandler) GetAllRoomTypeGet(w http.ResponseWriter, r *http.Request) {
	roomTypes, err := roomTypeHandler.roomTypeService.GetRoomTypeS()
	if err != nil {
		return
	}

	errTwo := json.NewEncoder(w).Encode(&roomTypes)
	if errTwo != nil {
		return
	}
}

func (roomTypeHandler *roomTypeHandler) UpdateRoomTypePatch(w http.ResponseWriter, r *http.Request) {
	var updRoomType entities.RoomType
	err := json.NewDecoder(r.Body).Decode(&updRoomType)
	if err != nil {
		return
	}

	errTwo := roomTypeHandler.roomTypeService.UpdateRoomTypeS(updRoomType)
	if errTwo != nil {
		return
	}
}
