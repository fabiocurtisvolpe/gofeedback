package repository

import (
	"gofeedback/internal/model"

	"gorm.io/gorm"
)

type AvaliacaoRepository struct {
	db *gorm.DB
}

func NewAvaliacaoRepository(db *gorm.DB) *AvaliacaoRepository {
	return &AvaliacaoRepository{db: db}
}

func (r *AvaliacaoRepository) CreateAvaliacao(av *model.Avaliacao) error {
	return r.db.Create(av).Error
}

func (r *AvaliacaoRepository) CountByInterval() (map[string]int64, error) {
	var result struct {
		Faixa1 int64
		Faixa2 int64
		Faixa3 int64
	}

	query := `
        SELECT
            COUNT(*) FILTER (WHERE nota BETWEEN 0 AND 3) AS faixa1,
            COUNT(*) FILTER (WHERE nota BETWEEN 4 AND 6) AS faixa2,
            COUNT(*) FILTER (WHERE nota BETWEEN 7 AND 10) AS faixa3
        FROM avaliacoes;
    `

	if err := r.db.Raw(query).Scan(&result).Error; err != nil {
		return nil, err
	}

	return map[string]int64{
		"0_3":  result.Faixa1,
		"4_6":  result.Faixa2,
		"7_10": result.Faixa3,
	}, nil
}
