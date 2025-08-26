package service

import (
	"fmt"

	"gitgub.com/Alksndr9/GO-CalculatorApp/internal/domain/entity"
	"github.com/Knetic/govaluate"
	"github.com/google/uuid"
)

type CalculationRepository interface {
	CreateCalculation(calc entity.Calculation) error

	GetAllCalculations() ([]entity.Calculation, error)
	GetCalculationByID(id string) (entity.Calculation, error)

	UpdateCalculation(calc entity.Calculation) error
	DeleteCalculation(id string) error
}

type calculationService struct {
	repo CalculationRepository
}

func NewCalculationService(repo CalculationRepository) *calculationService {
	return &calculationService{
		repo: repo,
	}
}

func CalculateExpression(expression string) (string, error) {
	expr, err := govaluate.NewEvaluableExpression(expression)
	if err != nil {
		return "", err
	}

	result, err := expr.Evaluate(nil)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%v", result), nil
}

func (s *calculationService) CreateCalculation(expression string) (entity.Calculation, error) {
	result, err := CalculateExpression(expression)
	if err != nil {
		return entity.Calculation{}, err
	}

	calc := entity.Calculation{
		ID:         uuid.NewString(),
		Expression: expression,
		Result:     result,
	}

	if err := s.repo.CreateCalculation(calc); err != nil {
		return entity.Calculation{}, err
	}

	return calc, nil
}

func (s *calculationService) GetAllCalculations() ([]entity.Calculation, error) {
	return s.repo.GetAllCalculations()
}

func (s *calculationService) UpdateCalculation(id, expression string) (entity.Calculation, error) {
	calc, err := s.repo.GetCalculationByID(id)
	if err != nil {
		return entity.Calculation{}, err
	}

	result, err := CalculateExpression(expression)
	if err != nil {
		return entity.Calculation{}, err
	}

	calc.Expression = expression
	calc.Result = result

	if err := s.repo.UpdateCalculation(calc); err != nil {
		return entity.Calculation{}, err
	}

	return calc, err
}

func (s *calculationService) DeleteCalculation(id string) error {
	return s.repo.DeleteCalculation(id)
}
