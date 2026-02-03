package repositories

import (
	"bookitRoom/entities"
	"fmt"

	"gorm.io/gorm"
)

type RoomRepository interface {
	AddRoom(room entities.Room) (int, error)
	GetAllRoom() ([]entities.Room, error)
	GetRoomById(roomId int) (entities.Room, error)
	DeleteRoom(roomId int) error
	DeleteRoomByHotelID(hotelID int) error
	UpdateRoom(updRoom entities.Room) error
	AddRoomPhoto(roomPhoto entities.RoomPhoto) error
	GetPhotoByRoomID(roomID int) ([]entities.RoomPhoto, error)
	DeleteRoomPhoto(photoID int) error
}
type roomRepository struct {
	gorm *gorm.DB
}

func NewRoomRepository(gorm *gorm.DB) RoomRepository {
	return &roomRepository{gorm: gorm}
}

func (roomRepository *roomRepository) AddRoom(room entities.Room) (int, error) {
	err := roomRepository.gorm.Create(&room).Error
	if err != nil {
		return 0, err
	}

	return room.ID, nil
}

func (roomRepository *roomRepository) DeleteRoom(roomId int) error {
	err := roomRepository.gorm.Delete(&entities.Room{}, roomId).Error
	if err != nil {
		return err
	}

	return nil
}

func (roomRepository *roomRepository) DeleteRoomByHotelID(hotelID int) error {
	err := roomRepository.gorm.Where("hotel_id = ?", hotelID).Delete(&entities.Room{}).Error
	if err != nil {
		return err
	}

	return nil
}

func (roomRepository *roomRepository) GetAllRoom() ([]entities.Room, error) {
	var rooms []entities.Room
	err := roomRepository.gorm.Preload("Conditions").Preload("RoomType").Find(&rooms).Error
	if err != nil {
		return []entities.Room{}, err
	}

	return rooms, nil
}

func (roomRepository *roomRepository) GetRoomById(roomId int) (entities.Room, error) {
	var room entities.Room
	err := roomRepository.gorm.Preload("Conditions").Preload("RoomType").First(&room, roomId).Error
	if err != nil {
		return entities.Room{}, err
	}

	return room, nil
}

func (roomRepository *roomRepository) UpdateRoom(updRoom entities.Room) error {
	fmt.Println("updRoom", updRoom)
	err := roomRepository.gorm.Select("Title", "Size", "HotelID", "Price", "MaxGuestCount", "Status", "RoomTypeID").Save(&updRoom).Error
	if err != nil {
		return err
	}

	return nil
}

func (roomRepository *roomRepository) AddRoomPhoto(roomPhoto entities.RoomPhoto) error {
	err := roomRepository.gorm.Create(&roomPhoto).Error
	if err != nil {
		return err
	}

	return nil
}

func (roomRepository *roomRepository) GetPhotoByRoomID(roomID int) ([]entities.RoomPhoto, error) {
	var roomPhoto []entities.RoomPhoto
	err := roomRepository.gorm.Where("room_id = ?", roomID).Find(&roomPhoto).Error
	if err != nil {
		return []entities.RoomPhoto{}, err
	}

	return roomPhoto, nil
}

func (roomRepository *roomRepository) DeleteRoomPhoto(photoID int) error {
	err := roomRepository.gorm.Delete(&entities.RoomPhoto{}, photoID).Error
	if err != nil {
		return err
	}

	return nil
}
