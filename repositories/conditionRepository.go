package repositories

import (
	"bookitRoom/entities"

	"gorm.io/gorm"
)

type ConditionRepository interface {
	AddCondition(condition entities.Condition) error
	DeleteCondition(condId int) error
	GetAllCondition() ([]entities.Condition, error)
	GetConditionById(condId int) (entities.Condition, error)
	UpdateCondition(updCond entities.Condition) error
}
type conditionRepository struct {
	gorm *gorm.DB
}

func NewConditionRepository(gorm *gorm.DB) ConditionRepository {
	return &conditionRepository{gorm: gorm}
}

func (conditionRepository *conditionRepository) AddCondition(condition entities.Condition) error {
	err := conditionRepository.gorm.Create(&condition).Error
	if err != nil {
		return err
	}

	return nil
}

func (conditionRepository *conditionRepository) DeleteCondition(condId int) error {
	err := conditionRepository.gorm.Delete(&entities.Condition{}, condId).Error
	if err != nil {
		return err
	}

	return nil
}

func (conditionRepository *conditionRepository) GetAllCondition() ([]entities.Condition, error) {
	var conditions []entities.Condition
	err := conditionRepository.gorm.Find(&conditions).Error
	if err != nil {
		return []entities.Condition{}, err
	}

	return conditions, nil
}

func (conditionRepository *conditionRepository) GetConditionById(condId int) (entities.Condition, error) {
	var condition entities.Condition
	err := conditionRepository.gorm.First(&condition, condId).Error
	if err != nil {
		return entities.Condition{}, err
	}

	return condition, nil
}

func (conditionRepository *conditionRepository) UpdateCondition(updCond entities.Condition) error {
	err := conditionRepository.gorm.Save(&updCond).Error
	if err != nil {
		return err
	}

	return nil
}
