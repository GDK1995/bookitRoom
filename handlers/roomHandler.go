package handlers

import (
	"bookitRoom/entitiesDTO"
	"bookitRoom/services"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type RoomHandler interface {
	AddRoomPost(w http.ResponseWriter, r *http.Request)
	DeleteRoomDelete(w http.ResponseWriter, r *http.Request)
	DeleteRoomByHotelIDDelete(w http.ResponseWriter, r *http.Request)
	GetAllRoomGet(w http.ResponseWriter, r *http.Request)
	UpdateRoomPatch(w http.ResponseWriter, r *http.Request)
	AddRoomPhotoPost(w http.ResponseWriter, r *http.Request)
	GetPhotoByRoomIDGet(w http.ResponseWriter, r *http.Request)
	DeletePhotoRoomDelete(w http.ResponseWriter, r *http.Request)
}

type roomHandler struct {
	roomService services.RoomService
}

func NewRoomHandler(roomService services.RoomService) RoomHandler {
	return &roomHandler{roomService: roomService}
}

func (roomHandler *roomHandler) AddRoomPost(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(20 << 20)
	if err != nil {
		return
	}

	hotelID, err := strconv.Atoi(r.FormValue("hotel_id"))
	if err != nil {
		fmt.Println("err", err)
		return
	}

	maxGuestCount, errTwo := strconv.Atoi(r.FormValue("max_guest_count"))
	if errTwo != nil {
		fmt.Println("errTwo", errTwo)
		return
	}

	roomTypeID, errThree := strconv.Atoi(r.FormValue("room_type_id"))
	if errThree != nil {
		fmt.Println("errThree", errThree)
		return
	}

	size, errFour := strconv.ParseFloat(r.FormValue("size"), 64)
	if errFour != nil {
		fmt.Println("errFour", errFour)
		return
	}

	price, errFive := strconv.ParseFloat(r.FormValue("price"), 64)
	if errFive != nil {
		fmt.Println("errFive", errFive)
		return
	}

	raw := r.FormValue("conditions")
	var conditionIDs []int
	errSix := json.Unmarshal([]byte(raw), &conditionIDs)
	if errSix != nil {
		return
	}

	roomDTO := entitiesDTO.RoomDTO{
		Title:         r.FormValue("title"),
		Size:          size,
		HotelID:       hotelID,
		Price:         price,
		MaxGuestCount: maxGuestCount,
		Status:        r.FormValue("status"),
		RoomTypeID:    roomTypeID,
		Conditions:    conditionIDs,
		Url:           r.MultipartForm.File["url"],
	}

	errSeven := roomHandler.roomService.AddRoomS(roomDTO)
	if errSeven != nil {
		return
	}
}

func (roomHandler *roomHandler) DeleteRoomDelete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	strId := vars["room_id"]

	id, err := strconv.Atoi(strId)
	if err != nil {
		return
	}

	errTwo := roomHandler.roomService.DeleteRoomS(id)
	if errTwo != nil {
		return
	}
}

func (roomHandler *roomHandler) DeleteRoomByHotelIDDelete(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	strId := vars["hotel_id"]

	hotelID, err := strconv.Atoi(strId)
	if err != nil {
		return
	}

	errTwo := roomHandler.roomService.DeleteRoomByHotelID(hotelID)
	if errTwo != nil {
		return
	}
}

func (roomHandler *roomHandler) GetAllRoomGet(w http.ResponseWriter, r *http.Request) {
	rooms, err := roomHandler.roomService.GetAllRoomS()
	if err != nil {
		return
	}

	errTwo := json.NewEncoder(w).Encode(&rooms)
	if errTwo != nil {
		return
	}
}

func (roomHandler *roomHandler) UpdateRoomPatch(w http.ResponseWriter, r *http.Request) {
	var roomDTO entitiesDTO.RoomUpdDTO
	err := json.NewDecoder(r.Body).Decode(&roomDTO)
	if err != nil {
		return
	}

	errTwo := roomHandler.roomService.UpdateRoomS(roomDTO)
	if errTwo != nil {
		return
	}
}

func (roomHandler *roomHandler) AddRoomPhotoPost(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(20 << 20)
	if err != nil {
		return
	}

	strId := r.FormValue("room_id")
	roomId, errThree := strconv.Atoi(strId)
	if errThree != nil {
		return
	}

	errTwo := roomHandler.roomService.AddRoomPhotoS(roomId, r.MultipartForm.File["url"])
	if errTwo != nil {
		return
	}
}

func (roomHandler *roomHandler) GetPhotoByRoomIDGet(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	strID := vars["room_id"]

	roomID, err := strconv.Atoi(strID)
	if err != nil {
		return
	}

	photoRooms, errTwo := roomHandler.roomService.GetRoomPhotoByIDS(roomID)
	if errTwo != nil {
		return
	}

	errThree := json.NewEncoder(w).Encode(&photoRooms)
	if errThree != nil {
		return
	}
}

func (roomHandler *roomHandler) DeletePhotoRoomDelete(w http.ResponseWriter, r *http.Request) {
	var roomPhotoIDs entitiesDTO.RoomPhotoDeleteDTO
	err := json.NewDecoder(r.Body).Decode(&roomPhotoIDs)
	if err != nil {
		return
	}

	errTwo := roomHandler.roomService.DeletePhotoRoomS(roomPhotoIDs)
	if errTwo != nil {
		return
	}
}
