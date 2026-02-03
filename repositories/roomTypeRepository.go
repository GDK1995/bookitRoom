package repositories

import (
	"bookitRoom/entities"

	"gorm.io/gorm"
)

type RoomTypeRepository interface {
	AddRoomType(roomType entities.RoomType) error
	DeleteRoomType(roomTypeId int) error
	GetAllRoomType() ([]entities.RoomType, error)
	GetRoomTypeById(roomTypeId int) (entities.RoomType, error)
	UpdateRoomType(updRoomType entities.RoomType) error
}

type roomTypeRepository struct {
	gorm *gorm.DB
}

func NewRoomTypeRepository(gorm *gorm.DB) RoomTypeRepository {
	return &roomTypeRepository{gorm: gorm}
}

func (roomTypeRepository *roomTypeRepository) AddRoomType(roomType entities.RoomType) error {
	err := roomTypeRepository.gorm.Create(&roomType).Error
	if err != nil {
		return err
	}

	return nil
}

func (roomTypeRepository *roomTypeRepository) DeleteRoomType(roomTypeId int) error {
	err := roomTypeRepository.gorm.Delete(&entities.RoomType{}, roomTypeId).Error
	if err != nil {
		return err
	}

	return nil
}

func (roomTypeRepository *roomTypeRepository) GetAllRoomType() ([]entities.RoomType, error) {
	var roomTypes []entities.RoomType
	err := roomTypeRepository.gorm.Find(&roomTypes).Error
	if err != nil {
		return []entities.RoomType{}, err
	}

	return roomTypes, nil
}

func (roomTypeRepository *roomTypeRepository) GetRoomTypeById(roomTypeId int) (entities.RoomType, error) {
	var roomType entities.RoomType
	err := roomTypeRepository.gorm.First(&roomType, roomTypeId).Error
	if err != nil {
		return entities.RoomType{}, err
	}

	return roomType, nil
}

func (roomTypeRepository *roomTypeRepository) UpdateRoomType(updRoomType entities.RoomType) error {
	err := roomTypeRepository.gorm.Save(&updRoomType).Error
	if err != nil {
		return err
	}

	return nil
}
