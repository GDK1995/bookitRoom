package repositories

import (
	"bookitRoom/entities"
	"fmt"

	"gorm.io/gorm"
)

type RoomConditionRepository interface {
	AddRoomCondition(roomCondition entities.RoomCondition) error
	DeleteRoomCondition(roomCondition entities.RoomCondition) error
	GetAllRoomCondition() ([]entities.RoomCondition, error)
}
type roomConditionRepository struct {
	gorm *gorm.DB
}

func NewRoomConditionRepository(gorm *gorm.DB) RoomConditionRepository {
	return &roomConditionRepository{gorm: gorm}
}

func (roomConditionRepository *roomConditionRepository) AddRoomCondition(roomCondition entities.RoomCondition) error {
	err := roomConditionRepository.gorm.Create(&roomCondition).Error
	if err != nil {
		return err
	}

	return nil
}

func (roomConditionRepository *roomConditionRepository) GetAllRoomCondition() ([]entities.RoomCondition, error) {
	var roomConds []entities.RoomCondition
	err := roomConditionRepository.gorm.Find(&roomConds).Error
	if err != nil {
		return []entities.RoomCondition{}, err
	}

	return roomConds, nil
}

func (roomConditionRepository *roomConditionRepository) DeleteRoomCondition(roomCondition entities.RoomCondition) error {
	fmt.Println("roomCondition delete", roomCondition.RoomID, roomCondition.ConditionID)
	rec := roomConditionRepository.gorm.Delete(&entities.RoomCondition{RoomID: roomCondition.RoomID, ConditionID: roomCondition.ConditionID})
	if rec.Error != nil {
		fmt.Println(rec.Error)
		return rec.Error
	}

	fmt.Println(rec.RowsAffected)

	return nil
}
