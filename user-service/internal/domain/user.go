package domain

import (
	"time"

	"gorm.io/gorm"
)

type Administrator struct {
    ID        uint           	`gorm:"primaryKey" json:"id"`
    Name      string            `json:"name"`
    Email     string         	`gorm:"uniqueIndex" json:"email"`
    Username  string         	`json:"username"`
    Picture   *string        	`json:"picture"`
    Password  string         	`json:"password"`
    Status    *bool          	`json:"status"`

    RoleID    uint              `gorm:"column:role_id" json:"role_id"`
    Role      AdministratorRole `gorm:"foreignKey:RoleID;references:ID" json:"role"`

    CreatedAt time.Time      	`json:"created_at"`
    UpdatedAt time.Time      	`json:"updated_at"`
    DeletedAt gorm.DeletedAt 	`gorm:"index" json:"deleted_at"`
}

type AdministratorRole struct {
    ID             uint            `gorm:"primaryKey" json:"id"`
    Name           string          `json:"name"`
    Status         *bool           `json:"status"`
    Administrators []Administrator `gorm:"foreignKey:RoleID;references:ID" json:"administrators,omitempty"`
}

type AdmincreateReq struct {
    Name        string       `json:"name"`
    Username    string       `json:"username"`
    Email       string       `json:"email"`
    Password    string       `json:"password"`
    RoleId      uint         `json:"roleId"`
}

type UserRepository interface {
    Create(dto AdmincreateReq) (*Administrator, error)
}

type UserUsecase interface {
    Create(dto AdmincreateReq) (*Administrator, error)
}