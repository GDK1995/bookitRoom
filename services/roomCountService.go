package services

import (
	"bookitRoom/entities"
	"bookitRoom/repositories"
)

type RoomCountService interface {
	AddRoomCountS(roomCount entities.RoomCount) error
	GetRoomCountByHotelIDS(hotelID int) (entities.RoomCount, error)
	DeleteRoomCountByHotelIDS(hotelID int) error
}

type roomCountService struct {
	roomCountRepository repositories.RoomCountRepository
}

func NewRoomCountService(roomCountRepository repositories.RoomCountRepository) RoomCountService {
	return &roomCountService{roomCountRepository: roomCountRepository}
}

func (roomCountService *roomCountService) AddRoomCountS(roomCount entities.RoomCount) error {
	err := roomCountService.roomCountRepository.AddRoomCount(roomCount)
	if err != nil {
		return err
	}

	return nil
}

func (roomCountService *roomCountService) GetRoomCountByHotelIDS(hotelID int) (entities.RoomCount, error) {
	roomCount, err := roomCountService.roomCountRepository.GetRoomCountByHotelID(hotelID)
	if err != nil {
		return entities.RoomCount{}, err
	}

	return roomCount, nil
}

func (roomCountService *roomCountService) DeleteRoomCountByHotelIDS(hotelID int) error {
	err := roomCountService.roomCountRepository.DeleteRoomCountByHotelID(hotelID)
	if err != nil {
		return err
	}

	return nil
}
