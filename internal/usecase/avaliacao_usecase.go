package usecase

import (
	"fmt"
	"gofeedback/internal/client"
	"gofeedback/internal/dto"
	"gofeedback/internal/model"
	"gofeedback/internal/repository"
	"log"
)

type AvaliacaoUseCase struct {
	repository         *repository.AvaliacaoRepository
	notificationClient *client.NotificationClient
}

func NewAvaliacaoUseCase(repo *repository.AvaliacaoRepository, client *client.NotificationClient) *AvaliacaoUseCase {
	return &AvaliacaoUseCase{repository: repo, notificationClient: client}
}

func (uc *AvaliacaoUseCase) CreateAvaliacao(av *model.Avaliacao) error {

	if err := uc.repository.CreateAvaliacao(av); err != nil {
		return err
	}

	if av.Urgencia == model.CRITICA {
		req := dto.NotificationRequest{
			Descricao: av.Descricao,
			Urgencia:  string(av.Urgencia),
			DataEnvio: av.DataEnvio.UTC().Format("2006-01-02T15:04:05.000"),
		}

		log.Printf("Enviando notificação urgente para avaliação: %s", req)

		_, err := uc.notificationClient.NotifyUrgent(req)
		if err != nil {
			return fmt.Errorf("erro ao enviar notificação urgente: %w", err)
		}
	}

	return nil
}

func (uc *AvaliacaoUseCase) GetNotasPorIntervalo() (map[string]int64, error) {
	return uc.repository.CountByInterval()
}
