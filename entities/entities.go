package entities

type Room struct {
	ID            int         `json:"id" gorm:"primaryKey"`
	Title         string      `json:"title" gorm:"not null"`
	Size          float64     `json:"size" gorm:"not null"`
	HotelID       int         `json:"hotel_id" gorm:"not null;index"`
	Price         float64     `json:"price" gorm:"not null"`
	MaxGuestCount int         `json:"maxGuestCount" gorm:"null;default:1"`
	Status        string      `json:"status" gorm:"type:status;not null"`
	RoomTypeID    int         `json:"room_type_id" gorm:"not null;index"`
	RoomType      RoomType    `gorm:"foreignKey:RoomTypeId;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Conditions    []Condition `gorm:"many2many:room_conditions;"`
}

type RoomType struct {
	ID    int    `json:"id" gorm:"primaryKey"`
	Title string `json:"title" gorm:"not null"`
}

type RoomPhoto struct {
	ID     int    `json:"id" gorm:"primaryKey"`
	RoomID int    `json:"room_id" gorm:"not null;index"`
	Url    string `json:"url" gorm:"not null"`
}

type Condition struct {
	ID   int    `json:"id" gorm:"primaryKey"`
	Name string `json:"name" gorm:"not null"`
	Code string `json:"code" gorm:"not null;unique"`
}

type RoomCondition struct {
	RoomID      int `gorm:"primaryKey"`
	ConditionID int `gorm:"primaryKey"`
}

type RoomCount struct {
	ID        int `json:"id" gorm:"primaryKey"`
	HotelID   int `json:"hotel_id" gorm:"not null"`
	RoomCount int `json:"room_count" gorm:"not null"`
}
