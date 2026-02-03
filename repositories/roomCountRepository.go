package repositories

import (
	"bookitRoom/entities"

	"gorm.io/gorm"
)

type RoomCountRepository interface {
	AddRoomCount(roomCount entities.RoomCount) error
	GetRoomCountByHotelID(hotelID int) (entities.RoomCount, error)
	DeleteRoomCountByHotelID(hotelID int) error
}

type roomCountRepository struct {
	gormDB *gorm.DB
}

func NewRoomCountRepository(gormDB *gorm.DB) RoomCountRepository {
	return &roomCountRepository{gormDB: gormDB}
}

func (roomCountRepository *roomCountRepository) AddRoomCount(roomCount entities.RoomCount) error {
	err := roomCountRepository.gormDB.Create(&roomCount).Error
	if err != nil {
		return err
	}

	return nil
}

func (roomCountRepository *roomCountRepository) GetRoomCountByHotelID(hotelID int) (entities.RoomCount, error) {
	var roomCount entities.RoomCount
	err := roomCountRepository.gormDB.Where("hotel_id = ?", hotelID).Find(&roomCount).Error
	if err != nil {
		return entities.RoomCount{}, err
	}

	return roomCount, nil
}

func (roomCountRepository *roomCountRepository) DeleteRoomCountByHotelID(hotelID int) error {
	err := roomCountRepository.gormDB.Where("hotel_id = ?", hotelID).Delete(&entities.RoomCount{}).Error
	if err != nil {
		return err
	}

	return nil
}
