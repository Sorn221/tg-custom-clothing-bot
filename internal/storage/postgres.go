package storage

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type PostgresRepository struct {
	db *gorm.DB
}

func NewPostgresRepository(dsn string) (*PostgresRepository, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Автомиграция
	err = db.AutoMigrate(&User{}, &GenerationRequest{})
	if err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return &PostgresRepository{db: db}, nil
}

func (r *PostgresRepository) SaveRequest(req *GenerationRequest) error {
	return r.db.Create(req).Error
}

func (r *PostgresRepository) GetUserRequests(userID int64, limit, offset int) ([]GenerationRequest, error) {
	var requests []GenerationRequest
	err := r.db.Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&requests).Error
	return requests, err
}

func (r *PostgresRepository) GetRequestByID(id uint) (*GenerationRequest, error) {
	var req GenerationRequest
	err := r.db.First(&req, id).Error
	return &req, err
}

func (r *PostgresRepository) UpdateRequest(req *GenerationRequest) error {
	return r.db.Save(req).Error
}

func (r *PostgresRepository) CreateUser(user *User) error {
	return r.db.FirstOrCreate(user, User{ID: user.ID}).Error
}

func (r *PostgresRepository) GetUserByID(id int64) (*User, error) {
	var user User
	err := r.db.First(&user, id).Error
	return &user, err
}

func (r *PostgresRepository) Close() error {
	sqlDB, err := r.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
