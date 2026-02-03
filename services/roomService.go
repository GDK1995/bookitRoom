package services

import (
	"bookitRoom/entities"
	"bookitRoom/entitiesDTO"
	"bookitRoom/repositories"
	"fmt"
	"mime/multipart"
)

type RoomService interface {
	AddRoomS(roomDTO entitiesDTO.RoomDTO) error
	DeleteRoomS(roomId int) error
	DeleteRoomByHotelID(hotelID int) error
	GetAllRoomS() ([]entities.Room, error)
	UpdateRoomS(updRoom entitiesDTO.RoomUpdDTO) error
	AddRoomPhotoS(roomId int, roomPhoto []*multipart.FileHeader) error
	GetRoomPhotoByIDS(roomID int) ([]entities.RoomPhoto, error)
	DeletePhotoRoomS(photoIDs entitiesDTO.RoomPhotoDeleteDTO) error
}

type roomService struct {
	roomRepository  repositories.RoomRepository
	roomCondService RoomCondService
}

func NewRoomService(roomRepository repositories.RoomRepository, roomCondService RoomCondService) RoomService {
	return &roomService{roomRepository: roomRepository, roomCondService: roomCondService}
}

func (roomService *roomService) AddRoomS(roomDTO entitiesDTO.RoomDTO) error {
	room := entities.Room{
		Title:         roomDTO.Title,
		Size:          roomDTO.Size,
		HotelID:       roomDTO.HotelID,
		Price:         roomDTO.Price,
		MaxGuestCount: roomDTO.MaxGuestCount,
		Status:        roomDTO.Status,
		RoomTypeID:    roomDTO.RoomTypeID,
	}

	addedRoomId, err := roomService.roomRepository.AddRoom(room)
	if err != nil {
		return err
	}

	errTwo := roomService.AddRoomPhotoS(addedRoomId, roomDTO.Url)
	if errTwo != nil {
		return errTwo
	}

	roomCondAddDTO := entitiesDTO.RoomCondAddDTO{
		RoomID:       addedRoomId,
		ConditionIDs: roomDTO.Conditions,
	}

	errThree := roomService.roomCondService.AddRoomCondS(roomCondAddDTO)
	if errThree != nil {
		return errThree
	}

	return nil
}

func (roomService *roomService) DeleteRoomS(roomId int) error {
	err := roomService.roomRepository.DeleteRoom(roomId)
	if err != nil {
		return err
	}

	return nil
}

func (roomService *roomService) DeleteRoomByHotelID(hotelID int) error {
	err := roomService.roomRepository.DeleteRoomByHotelID(hotelID)
	if err != nil {
		return err
	}

	return nil
}

func (roomService *roomService) GetAllRoomS() ([]entities.Room, error) {
	rooms, err := roomService.roomRepository.GetAllRoom()
	if err != nil {
		return nil, err
	}

	return rooms, nil
}

func (roomService *roomService) UpdateRoomS(updRoom entitiesDTO.RoomUpdDTO) error {
	room, err := roomService.roomRepository.GetRoomById(updRoom.ID)
	if err != nil {
		return err
	}

	if updRoom.Title != "" && room.Title != updRoom.Title {
		room.Title = updRoom.Title
	}
	if updRoom.Size != 0 && room.Size != updRoom.Size {
		room.Size = updRoom.Size
	}
	if updRoom.HotelID != 0 && room.HotelID != updRoom.HotelID {
		room.HotelID = updRoom.HotelID
	}
	if updRoom.Price != 0 && room.Price != updRoom.Price {
		room.Price = updRoom.Price
	}
	if updRoom.MaxGuestCount != 0 && room.MaxGuestCount != updRoom.MaxGuestCount {
		room.MaxGuestCount = updRoom.MaxGuestCount
	}
	if updRoom.Status != "" && room.Status != updRoom.Status {
		room.Status = updRoom.Status
	}
	if updRoom.RoomTypeID != 0 && room.RoomTypeID != updRoom.RoomTypeID {
		room.RoomTypeID = updRoom.RoomTypeID
	}
	if updRoom.Conditions != nil {
		roomConditions := entitiesDTO.RoomCondAddDTO{RoomID: updRoom.ID, ConditionIDs: updRoom.Conditions}
		errThree := roomService.roomCondService.UpdateRoomCondS(roomConditions, room.Conditions)
		if errThree != nil {
			return errThree
		}
	}

	errTwo := roomService.roomRepository.UpdateRoom(room)
	if errTwo != nil {
		return errTwo
	}

	return nil
}

func (roomService *roomService) AddRoomPhotoS(roomId int, roomPhoto []*multipart.FileHeader) error {
	_, errFour := roomService.roomRepository.GetRoomById(roomId)
	if errFour != nil {
		return errFour
	}

	photoUpload := NewPhotoService("/app/uploads")

	for _, header := range roomPhoto {
		file, err := header.Open()
		if err != nil {
			return err
		}

		url, errTwo := photoUpload.SavePhoto(file, header)
		file.Close()

		if errTwo != nil {
			return errTwo
		}

		fmt.Println("url", url)

		roomPhotos := entities.RoomPhoto{
			RoomID: roomId,
			Url:    url,
		}

		errThree := roomService.roomRepository.AddRoomPhoto(roomPhotos)
		if errThree != nil {
			return errThree
		}
	}

	return nil
}

func (roomService *roomService) GetRoomPhotoByIDS(roomID int) ([]entities.RoomPhoto, error) {
	roomPhoto, err := roomService.roomRepository.GetPhotoByRoomID(roomID)
	if err != nil {
		return nil, err
	}

	return roomPhoto, nil
}

func (roomService *roomService) DeletePhotoRoomS(photoIDs entitiesDTO.RoomPhotoDeleteDTO) error {
	for _, photoID := range photoIDs.RoomIDs {
		err := roomService.roomRepository.DeleteRoomPhoto(photoID)
		if err != nil {
			return err
		}
	}

	return nil
}
