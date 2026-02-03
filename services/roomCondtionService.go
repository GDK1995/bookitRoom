package services

import (
	"bookitRoom/entities"
	"bookitRoom/entitiesDTO"
	"bookitRoom/repositories"
	"fmt"
)

type RoomCondService interface {
	AddRoomCondS(roomCond entitiesDTO.RoomCondAddDTO) error
	GetAllRoomConditionS() ([]entities.RoomCondition, error)
	UpdateRoomCondS(roomCondDTO entitiesDTO.RoomCondAddDTO, oldConds []entities.Condition) error
}

type roomCondService struct {
	roomCondRepository repositories.RoomConditionRepository
}

func NewRoomCondService(roomCondRepository repositories.RoomConditionRepository) RoomCondService {
	return &roomCondService{roomCondRepository: roomCondRepository}
}

func (roomCondService *roomCondService) AddRoomCondS(roomCond entitiesDTO.RoomCondAddDTO) error {
	for _, value := range roomCond.ConditionIDs {
		aRoomCond := entities.RoomCondition{
			RoomID:      roomCond.RoomID,
			ConditionID: value,
		}
		err := roomCondService.roomCondRepository.AddRoomCondition(aRoomCond)
		if err != nil {
			return err
		}
	}

	return nil
}

func (roomCondService *roomCondService) GetAllRoomConditionS() ([]entities.RoomCondition, error) {
	condition, err := roomCondService.roomCondRepository.GetAllRoomCondition()
	if err != nil {
		return nil, err
	}

	return condition, nil
}

func (roomCondService *roomCondService) UpdateRoomCondS(roomCondDTO entitiesDTO.RoomCondAddDTO, oldConds []entities.Condition) error {
	oldMap := make(map[int]struct{})
	for _, id := range oldConds {
		oldMap[id.ID] = struct{}{}
	}

	newMap := make(map[int]struct{})
	for _, id := range roomCondDTO.ConditionIDs {
		newMap[id] = struct{}{}
	}

	for oldID := range oldMap {
		if _, ok := newMap[oldID]; !ok {
			fmt.Println("oldID", oldID)
			roomOldCondition := entities.RoomCondition{RoomID: roomCondDTO.RoomID, ConditionID: oldID}
			err := roomCondService.roomCondRepository.DeleteRoomCondition(roomOldCondition)
			if err != nil {
				return err
			}
		}
	}

	fmt.Println("oldMap", oldMap)
	fmt.Println("newMap", newMap)

	for newID := range newMap {
		if _, ok := oldMap[newID]; !ok {
			fmt.Println("newID", newID)
			roomCondition := entities.RoomCondition{RoomID: roomCondDTO.RoomID, ConditionID: newID}
			err := roomCondService.roomCondRepository.AddRoomCondition(roomCondition)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
