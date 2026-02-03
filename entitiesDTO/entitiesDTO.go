package entitiesDTO

import "mime/multipart"

type RoomDTO struct {
	ID            int                     `json:"id"`
	Title         string                  `json:"title"`
	Size          float64                 `json:"size"`
	HotelID       int                     `json:"hotel_id"`
	Price         float64                 `json:"price"`
	MaxGuestCount int                     `json:"max_guest_count"`
	Status        string                  `json:"status"`
	RoomTypeID    int                     `json:"room_type_id"`
	Conditions    []int                   `json:"conditions"`
	Url           []*multipart.FileHeader `json:"url"`
}

type RoomUpdDTO struct {
	ID            int     `json:"id"`
	Title         string  `json:"title"`
	Size          float64 `json:"size"`
	HotelID       int     `json:"hotel_id"`
	Price         float64 `json:"price"`
	MaxGuestCount int     `json:"max_guest_count"`
	Status        string  `json:"status"`
	RoomTypeID    int     `json:"room_type_id"`
	Conditions    []int   `json:"conditions"`
}

type RoomPhotoDTO struct {
	ID     int                     `json:"id"`
	RoomID int                     `json:"room_id"`
	Url    []*multipart.FileHeader `json:"url"`
}

type RoomPhotoDeleteDTO struct {
	RoomIDs []int `json:"room_ids"`
}

type RoomCondAddDTO struct {
	RoomID       int
	ConditionIDs []int
}

type HotelIDsDTO struct {
	HotelID int `json:"hotel_id"`
}

type RoomCountDTO struct {
	HotelID   int `json:"hotel_id"`
	RoomCount int `json:"room_count"`
}
