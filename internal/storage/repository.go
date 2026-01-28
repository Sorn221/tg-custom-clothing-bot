package storage

//import "gorm.io/gorm"

type Repository interface {
	SaveRequest(req *GenerationRequest) error
	GetUserRequests(userID int64, limit, offset int) ([]GenerationRequest, error)
	GetRequestByID(id uint) (*GenerationRequest, error)
	UpdateRequest(req *GenerationRequest) error
	CreateUser(user *User) error
	GetUserByID(id int64) (*User, error)
	Close() error
}
