package clients

import (
	"context"
	"errors"
	"markitoit-svc-golden/internal/domain/contracts"
	"markitoit-svc-golden/internal/domain/models"
	"markitoit-svc-golden/internal/domain/types"
	"strings"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var _ contracts.Repository = (*PostgresRepository)(nil)

var (
	ErrDSNRequired    = errors.New("dsn is required")
	ErrIdRequired     = errors.New("id is required")
	ErrModelRequired  = errors.New("model is required")
	ErrRecordNotFound = errors.New("record not found")
	ErrNoRowsAffected = errors.New("no rows affected")
)

type PostgresRepository struct {
	db *gorm.DB
}

type credentialEntity struct {
	ID        string    `gorm:"column:id;primaryKey;type:uuid"`
	Username  string    `gorm:"column:username;not null"`
	Hash      string    `gorm:"column:hash;not null"`
	Tags      string    `gorm:"column:tags;not null"`
	CreatedAt time.Time `gorm:"column:created_at;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null"`
}

func (credentialEntity) TableName() string {
	return "credentials"
}

func NewPostgresRepository(dsn string) (*PostgresRepository, error) {
	if strings.TrimSpace(dsn) == "" {
		return nil, ErrDSNRequired
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(&credentialEntity{}); err != nil {
		return nil, err
	}

	return &PostgresRepository{db: db}, nil
}

func (r *PostgresRepository) Ping(ctx context.Context) error {
	sqlDB, err := r.db.DB()
	if err != nil {
		return err
	}

	return sqlDB.PingContext(ctx)
}

func (r *PostgresRepository) Save(model *models.Credential) error {
	entity, err := newCredentialEntity(model)
	if err != nil {
		return err
	}

	return r.db.Create(entity).Error
}

func (r *PostgresRepository) Update(model *models.Credential) error {
	entity, err := newCredentialEntity(model)
	if err != nil {
		return err
	}

	result := r.db.Model(&credentialEntity{}).
		Where("id = ?", entity.ID).
		Updates(map[string]any{
			"username":   entity.Username,
			"hash":       entity.Hash,
			"tags":       entity.Tags,
			"updated_at": entity.UpdatedAt,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return ErrRecordNotFound
		}
		return ErrNoRowsAffected
	}

	return nil
}

func (r *PostgresRepository) Get(id *types.Id) (*models.Credential, error) {
	if id == nil {
		return nil, ErrIdRequired
	}

	var entity credentialEntity
	if err := r.db.Where("id = ?", id.Value()).First(&entity).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRecordNotFound
		}

		return nil, ErrNoRowsAffected
	}

	return entity.toDomain()
}

func (r *PostgresRepository) GetByUsername(username *types.Username) (*models.Credential, error) {
	if username == nil {
		return nil, types.ErrInvalidUsername
	}

	var entity credentialEntity
	if err := r.db.Where("username = ?", username.Value()).First(&entity).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRecordNotFound
		}

		return nil, ErrNoRowsAffected
	}

	return entity.toDomain()
}

func (r *PostgresRepository) Delete(id *types.Id) error {
	if id == nil {
		return ErrIdRequired
	}

	result := r.db.Where("id = ?", id.Value()).Delete(&credentialEntity{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return ErrRecordNotFound
		}
		return ErrNoRowsAffected
	}

	return nil
}

func newCredentialEntity(model *models.Credential) (*credentialEntity, error) {
	if model == nil {
		return nil, ErrModelRequired
	}

	return &credentialEntity{
		ID:        model.Id.Value(),
		Username:  model.Username.Value(),
		Hash:      model.Hash.Value(),
		Tags:      model.Tags.String(),
		CreatedAt: model.CreatedAt,
		UpdatedAt: model.UpdatedAt,
	}, nil
}

func (e credentialEntity) toDomain() (*models.Credential, error) {
	model, errs := models.NewExistingCredential(
		e.ID,
		e.Username,
		e.Hash,
		e.Tags,
		e.CreatedAt,
		e.UpdatedAt,
	)
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	return model, nil
}
