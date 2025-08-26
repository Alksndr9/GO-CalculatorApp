package repository

import (
	"gitgub.com/Alksndr9/GO-CalculatorApp/internal/domain/entity"
	"gorm.io/gorm"
)

type calculationRepository struct {
	db *gorm.DB
}

func NewCalculationRepository(db *gorm.DB) *calculationRepository {
	return &calculationRepository{
		db: db,
	}
}

func (r *calculationRepository) CreateCalculation(calc entity.Calculation) error {
	return r.db.Create(&calc).Error
}

func (r *calculationRepository) GetAllCalculations() ([]entity.Calculation, error) {
	var calculations []entity.Calculation

	if err := r.db.Find(&calculations).Error; err != nil {
		return nil, err
	}

	return calculations, nil
}

func (r *calculationRepository) GetCalculationByID(id string) (entity.Calculation, error) {
	var calculation entity.Calculation

	if err := r.db.First(&calculation, "id = ?", id).Error; err != nil {
		return entity.Calculation{}, err
	}

	return calculation, nil
}

func (r *calculationRepository) UpdateCalculation(calc entity.Calculation) error {
	return r.db.Save(&calc).Error
}

func (r *calculationRepository) DeleteCalculation(id string) error {
	return r.db.Delete(&entity.Calculation{}, "id = ?", id).Error
}
