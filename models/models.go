package models

import "time"

type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Username  string    `json:"username" gorm:"uniqueIndex;size:50;not null"`
	Password  string    `json:"-" gorm:"size:255;not null"`
	Role      string    `json:"role" gorm:"size:20;default:admin"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Student struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	StudentNo  string    `json:"student_no" gorm:"uniqueIndex;size:20;not null"`
	Name       string    `json:"name" gorm:"size:50;not null"`
	Gender     string    `json:"gender" gorm:"size:10;not null"`
	Department string    `json:"department" gorm:"size:100"`
	Phone      string    `json:"phone" gorm:"size:20"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Building struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"uniqueIndex;size:50;not null"`
	Gender    string    `json:"gender" gorm:"size:10;not null"`
	Floors    int       `json:"floors" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Room struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	BuildingID uint      `json:"building_id" gorm:"not null;index"`
	Building   Building  `json:"building,omitempty" gorm:"foreignKey:BuildingID"`
	RoomNo     string    `json:"room_no" gorm:"size:20;not null"`
	Capacity   int       `json:"capacity" gorm:"not null"`
	Occupied   int       `json:"occupied" gorm:"default:0"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Allocation struct {
	ID         uint       `json:"id" gorm:"primaryKey"`
	StudentID  uint       `json:"student_id" gorm:"not null;index"`
	Student    Student    `json:"student,omitempty" gorm:"foreignKey:StudentID"`
	RoomID     uint       `json:"room_id" gorm:"not null;index"`
	Room       Room       `json:"room,omitempty" gorm:"foreignKey:RoomID"`
	BedNo      int        `json:"bed_no" gorm:"not null"`
	CheckIn    time.Time  `json:"check_in" gorm:"not null"`
	CheckOut   *time.Time `json:"check_out"`
	Status     string     `json:"status" gorm:"size:20;default:active"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type Repair struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	RoomID      uint      `json:"room_id" gorm:"not null;index"`
	Room        Room      `json:"room,omitempty" gorm:"foreignKey:RoomID"`
	StudentID   uint      `json:"student_id" gorm:"not null;index"`
	Student     Student   `json:"student,omitempty" gorm:"foreignKey:StudentID"`
	Description string    `json:"description" gorm:"type:text;not null"`
	Status      string    `json:"status" gorm:"size:20;default:pending"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type DashboardStats struct {
	StudentCount   int64 `json:"student_count"`
	BuildingCount  int64 `json:"building_count"`
	RoomCount      int64 `json:"room_count"`
	OccupiedBeds   int64 `json:"occupied_beds"`
	AvailableBeds  int64 `json:"available_beds"`
	PendingRepairs int64 `json:"pending_repairs"`
}
