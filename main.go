package main

import (
	"bookitRoom/entities"
	"bookitRoom/entitiesDTO"
	"bookitRoom/handlers"
	"bookitRoom/rabbit"
	"bookitRoom/repositories"
	"bookitRoom/services"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/streadway/amqp"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var gormDB *gorm.DB

func InitDB() {
	connection := "user=postgres password=Postgresql1995! dbname=bookitRoom host=room-db port=5432 sslmode=disable"
	var err error

	for i := 1; i <= 15; i++ {
		gormDB, err = gorm.Open(postgres.Open(connection), &gorm.Config{})
		if err == nil {
			fmt.Println("Connected to DB")
			break
		}
		fmt.Printf("DB not ready, retry %d/15: %v\n", i, err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}

	gormDB.Exec(`
            DO $$
            BEGIN
                IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'status') THEN
                    CREATE TYPE status AS ENUM ('pending', 'confirmed', 'checked_in', 'checked_out', 'canceled', 'no_show');
                END IF;
            END$$;
        `)

	errTwo := gormDB.AutoMigrate(&entities.RoomType{}, &entities.Condition{}, &entities.RoomPhoto{}, &entities.Room{}, &entities.RoomCondition{}, &entities.RoomCount{})
	if errTwo != nil {
		fmt.Println("Failed to auto-migrate: %v", errTwo)
	}
}

func CloseDB() {
	db, err := gormDB.DB()
	if err != nil {
		return
	}

	errTwo := db.Close()
	if errTwo != nil {
		return
	}
}

func main() {
	InitDB()
	defer CloseDB()

	rabbitURL := "amqp://guest:guest@rabbitmq:5672/"
	conn, err := amqp.Dial(rabbitURL)
	if err != nil {
		fmt.Println(err, "Failed to connect to RabbitMQ")
	}
	defer conn.Close()

	//room delete consume
	roomDeleteCh, errTwo := conn.Channel()
	if errTwo != nil {
		log.Fatal("Channel error ", errTwo)
	}
	defer roomDeleteCh.Close()

	hotelIDMsgs, errThree := rabbit.DeclareRoomDeleteConsume(roomDeleteCh)
	if errThree != nil {
		fmt.Println("Failed")
	}

	//room count consume
	roomCountCh, errSix := conn.Channel()
	if errSix != nil {
		log.Fatal("Channel error ", errSix)
	}
	defer roomCountCh.Close()

	roomCountMsgs, errSeven := rabbit.DeclareRoomCountConsume(roomCountCh)
	if errSeven != nil {
		return
	}

	var roomTypeRepository repositories.RoomTypeRepository
	roomTypeRepo := repositories.NewRoomTypeRepository(gormDB)
	roomTypeRepository = roomTypeRepo

	var conditionRepository repositories.ConditionRepository
	conditionRepo := repositories.NewConditionRepository(gormDB)
	conditionRepository = conditionRepo

	var roomRepository repositories.RoomRepository
	roomRepo := repositories.NewRoomRepository(gormDB)
	roomRepository = roomRepo

	var roomCondRepository repositories.RoomConditionRepository
	roomCondRepo := repositories.NewRoomConditionRepository(gormDB)
	roomCondRepository = roomCondRepo

	var roomCountRepository repositories.RoomCountRepository
	roomCountRepo := repositories.NewRoomCountRepository(gormDB)
	roomCountRepository = roomCountRepo

	var roomTypeService services.RoomTypeService
	roomTypeServ := services.NewRoomTypeService(roomTypeRepository)
	roomTypeService = roomTypeServ

	var conditionService services.ConditionService
	conditionServ := services.NewConditionService(conditionRepository)
	conditionService = conditionServ

	var roomCondService services.RoomCondService
	roomCondServ := services.NewRoomCondService(roomCondRepository)
	roomCondService = roomCondServ

	var roomService services.RoomService
	roomServ := services.NewRoomService(roomRepository, roomCondService)
	roomService = roomServ

	var roomCountService services.RoomCountService
	rooCountServ := services.NewRoomCountService(roomCountRepository)
	roomCountService = rooCountServ

	var roomTypeHandler handlers.RoomTypeHandler
	roomTypeHand := handlers.NewRoomTypeHandler(roomTypeService)
	roomTypeHandler = roomTypeHand

	var conditionHandler handlers.ConditionHandler
	conditionHand := handlers.NewConditionHandler(conditionService)
	conditionHandler = conditionHand

	var roomHandler handlers.RoomHandler
	roomHand := handlers.NewRoomHandler(roomService)
	roomHandler = roomHand

	var roomCondHandler handlers.RoomCondHandler
	roomCondHandl := handlers.NewRoomCondHandler(roomCondService)
	roomCondHandler = roomCondHandl

	var roomCountHandler handlers.RoomCountHandler
	roomCountHandl := handlers.NewRoomCountHandler(roomCountService)
	roomCountHandler = roomCountHandl

	go func() {
		for hotelIDMsg := range hotelIDMsgs {
			var hotelIDsDTO entitiesDTO.HotelIDsDTO
			errFour := json.Unmarshal(hotelIDMsg.Body, &hotelIDsDTO)
			if errFour != nil {
				continue
			}
			fmt.Println("consume", hotelIDsDTO)
			errTen := roomService.DeleteRoomByHotelID(hotelIDsDTO.HotelID)
			if errTen != nil {
				hotelIDMsg.Nack(false, true)
				continue
			}
			hotelIDMsg.Ack(false)
		}
	}()

	go func() {
		for roomCountMsg := range roomCountMsgs {
			var roomCount entities.RoomCount
			errEight := json.Unmarshal(roomCountMsg.Body, &roomCount)
			if errEight != nil {
				continue
			}
			fmt.Println("roomCount", roomCount)

			errNine := roomCountService.AddRoomCountS(roomCount)
			if errNine != nil {
				roomCountMsg.Nack(false, true)
				continue
			}

			roomCountMsg.Ack(false)
		}
	}()

	router := mux.NewRouter()
	router.HandleFunc("/room", roomHandler.AddRoomPost).Methods("POST")
	router.HandleFunc("/room", roomHandler.GetAllRoomGet).Methods("GET")
	router.HandleFunc("/room", roomHandler.UpdateRoomPatch).Methods("PATCH")
	router.HandleFunc("/room/{room_id}", roomHandler.DeleteRoomDelete).Methods("DELETE")
	router.HandleFunc("/room/{hotel_id}", roomHandler.DeleteRoomByHotelIDDelete).Methods("DELETE")

	router.HandleFunc("/room-photo", roomHandler.AddRoomPhotoPost).Methods("POST")
	router.HandleFunc("/room-photo/{room_id}", roomHandler.GetPhotoByRoomIDGet).Methods("GET")
	router.HandleFunc("/room-photo", roomHandler.DeletePhotoRoomDelete).Methods("DELETE")

	router.HandleFunc("/room-type", roomTypeHandler.GetAllRoomTypeGet).Methods("GET")
	router.HandleFunc("/room-type/{type_id}", roomTypeHandler.DeleteRoomTypeDelete).Methods("DELETE")
	router.HandleFunc("/room-type", roomTypeHandler.UpdateRoomTypePatch).Methods("PATCH")
	router.HandleFunc("/room-type", roomTypeHandler.AddRoomTypePost).Methods("POST")

	router.HandleFunc("/condition", conditionHandler.GetConditionGet).Methods("GET")
	router.HandleFunc("/condition/{cond_id}", conditionHandler.DeleteConditionDelete).Methods("DELETE")
	router.HandleFunc("/condition", conditionHandler.UpdateConditionPatch).Methods("PATCH")
	router.HandleFunc("/condition", conditionHandler.AddConditionPost).Methods("POST")

	router.HandleFunc("/room-condition", roomCondHandler.GetAllRoomCondGet).Methods("GET")

	router.HandleFunc("/room-count", roomCountHandler.AddRoomCountPost).Methods("POST")
	router.HandleFunc("/room-count/{hotel_id}", roomCountHandler.GetRoomCountByHotelGet).Methods("GET")
	router.HandleFunc("/room-count/{hotel_id}", roomCountHandler.DeleteRoomCountByHotelDelete).Methods("DELETE")

	server := http.Server{
		Addr:    ":5053",
		Handler: router,
	}
	errFive := server.ListenAndServe()
	if errFive != nil {
		log.Fatal("Server can not start : ", errFive)
	}
}
