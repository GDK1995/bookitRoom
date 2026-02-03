package services

import (
	"bookitRoom/entities"
	"bookitRoom/repositories"
)

type ConditionService interface {
	AddConditionS(cond entities.Condition) error
	DeleteConditionS(condId int) error
	UpdateConditionS(updCond entities.Condition) error
	GetAllConditionS() ([]entities.Condition, error)
}

type conditionService struct {
	conditionRepository repositories.ConditionRepository
}

func NewConditionService(conditionRepository repositories.ConditionRepository) ConditionService {
	return &conditionService{conditionRepository: conditionRepository}
}

func (conditionService *conditionService) AddConditionS(cond entities.Condition) error {
	err := conditionService.conditionRepository.AddCondition(cond)
	if err != nil {
		return err
	}

	return nil
}

func (conditionService *conditionService) DeleteConditionS(condId int) error {
	err := conditionService.conditionRepository.DeleteCondition(condId)
	if err != nil {
		return err
	}

	return nil
}

func (conditionService *conditionService) UpdateConditionS(updCond entities.Condition) error {
	condition, err := conditionService.conditionRepository.GetConditionById(updCond.ID)
	if err != nil {
		return err
	}

	if updCond.Name != "" && condition.Name != updCond.Name {
		condition.Name = updCond.Name
	}
	if updCond.Code != "" && condition.Code != updCond.Code {
		condition.Code = updCond.Code
	}

	errTwo := conditionService.conditionRepository.UpdateCondition(condition)
	if errTwo != nil {
		return errTwo
	}

	return nil
}

func (conditionService *conditionService) GetAllConditionS() ([]entities.Condition, error) {
	condition, err := conditionService.conditionRepository.GetAllCondition()
	if err != nil {
		return nil, err
	}

	return condition, nil
}
