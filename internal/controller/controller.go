package controller

import (
	"net/http"

	"gitgub.com/Alksndr9/GO-CalculatorApp/internal/domain/entity"
	"github.com/labstack/echo/v4"
)

type CalculationService interface {
	CreateCalculation(expression string) (entity.Calculation, error)

	GetAllCalculations() ([]entity.Calculation, error)

	UpdateCalculation(id, expression string) (entity.Calculation, error)
	DeleteCalculation(id string) error
}

type CalculationRequest struct {
	Expression string `json:"expression"`
}

type calculationController struct {
	service CalculationService
}

func NewCalculationController(service CalculationService) *calculationController {
	return &calculationController{
		service: service,
	}
}

func (c *calculationController) GetCalculations(ctx echo.Context) error {
	calculations, err := c.service.GetAllCalculations()
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": "Could not get calculations"})
	}

	return ctx.JSON(http.StatusOK, calculations)
}

func (c *calculationController) PostCalculations(ctx echo.Context) error {
	var req CalculationRequest
	if err := ctx.Bind(&req); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	calc, err := c.service.CreateCalculation(req.Expression)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": "Could not add calculation"})
	}

	return ctx.JSON(http.StatusCreated, calc)
}

func (c *calculationController) PatchCalculations(ctx echo.Context) error {
	id := ctx.Param("id")
	var req CalculationRequest

	if err := ctx.Bind(&req); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	calc, err := c.service.UpdateCalculation(id, req.Expression)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": "Could not update calculation"})
	}

	return ctx.JSON(http.StatusOK, calc)
}

func (c *calculationController) DeleteCalculations(ctx echo.Context) error {
	id := ctx.Param("id")
	if err := c.service.DeleteCalculation(id); err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": "Could not delete calculation"})
	}

	return ctx.NoContent(http.StatusNoContent)
}
