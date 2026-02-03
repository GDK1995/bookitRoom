package handlers

import (
	"bookitRoom/entities"
	"bookitRoom/services"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type RoomCountHandler interface {
	AddRoomCountPost(w http.ResponseWriter, r *http.Request)
	GetRoomCountByHotelGet(w http.ResponseWriter, r *http.Request)
	DeleteRoomCountByHotelDelete(w http.ResponseWriter, r *http.Request)
}

type roomCountHandler struct {
	roomCountService services.RoomCountService
}

func NewRoomCountHandler(roomCountService services.RoomCountService) RoomCountHandler {
	return &roomCountHandler{roomCountService: roomCountService}
}

func (roomCountHandler *roomCountHandler) AddRoomCountPost(w http.ResponseWriter, r *http.Request) {
	var roomCount entities.RoomCount
	err := json.NewDecoder(r.Body).Decode(&roomCount)
	if err != nil {
		return
	}

	errTwo := roomCountHandler.roomCountService.AddRoomCountS(roomCount)
	if errTwo != nil {
		return
	}
}

func (roomCountHandler *roomCountHandler) GetRoomCountByHotelGet(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	strID := vars["hotel_id"]

	hotelID, err := strconv.Atoi(strID)
	if err != nil {
		return
	}

	roomCount, errTwo := roomCountHandler.roomCountService.GetRoomCountByHotelIDS(hotelID)
	if errTwo != nil {
		return
	}

	errThree := json.NewEncoder(w).Encode(&roomCount)
	if errThree != nil {
		return
	}
}

func (roomCountHandler *roomCountHandler) DeleteRoomCountByHotelDelete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	strID := vars["hotel_id"]

	hotelID, err := strconv.Atoi(strID)
	if err != nil {
		return
	}

	errTwo := roomCountHandler.roomCountService.DeleteRoomCountByHotelIDS(hotelID)
	if errTwo != nil {
		return
	}
}
