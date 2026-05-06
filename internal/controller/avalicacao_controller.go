package controller

import (
	"gofeedback/internal/model"
	"gofeedback/internal/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AvaliacaoController struct {
	uca *usecase.AvaliacaoUseCase
}

func NewAvaliacaoController(uc *usecase.AvaliacaoUseCase) *AvaliacaoController {
	return &AvaliacaoController{uca: uc}
}

func (c *AvaliacaoController) CreateAvaliacao(ctx *gin.Context) {
	var av model.Avaliacao

	if err := ctx.BindJSON(&av); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := c.uca.CreateAvaliacao(&av); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"success": true,
	})
}

func (c *AvaliacaoController) GetNotasPorIntervalo(ctx *gin.Context) {
	result, err := c.uca.GetNotasPorIntervalo()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "erro ao buscar estatísticas",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"intervalos": result,
	})
}
