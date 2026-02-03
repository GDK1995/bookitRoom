package services

import (
	"bookitRoom/entities"
	"bookitRoom/repositories"
)

type RoomTypeService interface {
	AddRoomTypeS(roomType entities.RoomType) error
	DeleteRoomTypeS(roomTypeId int) error
	GetRoomTypeS() ([]entities.RoomType, error)
	UpdateRoomTypeS(updRoomType entities.RoomType) error
}

type roomTypeService struct {
	roomTypeRepository repositories.RoomTypeRepository
}

func NewRoomTypeService(roomTypeRepository repositories.RoomTypeRepository) RoomTypeService {
	return &roomTypeService{roomTypeRepository: roomTypeRepository}
}

func (roomTypeService *roomTypeService) AddRoomTypeS(roomType entities.RoomType) error {
	err := roomTypeService.roomTypeRepository.AddRoomType(roomType)
	if err != nil {
		return err
	}

	return nil
}

func (roomTypeService *roomTypeService) DeleteRoomTypeS(roomTypeId int) error {
	err := roomTypeService.roomTypeRepository.DeleteRoomType(roomTypeId)
	if err != nil {
		return err
	}

	return nil
}

func (roomTypeService *roomTypeService) GetRoomTypeS() ([]entities.RoomType, error) {
	roomTypes, err := roomTypeService.roomTypeRepository.GetAllRoomType()
	if err != nil {
		return nil, err
	}

	return roomTypes, nil
}

func (roomTypeService *roomTypeService) UpdateRoomTypeS(updRoomType entities.RoomType) error {
	roomType, err := roomTypeService.roomTypeRepository.GetRoomTypeById(updRoomType.ID)
	if err != nil {
		return err
	}

	if updRoomType.Title != "" && roomType.Title != updRoomType.Title {
		roomType.Title = updRoomType.Title
	}

	errTwo := roomTypeService.roomTypeRepository.UpdateRoomType(roomType)
	if errTwo != nil {
		return errTwo
	}

	return nil
}
