package model

type Urgencia string

const (
	CRITICA  Urgencia = "CRITICA"
	MODERADA Urgencia = "MODERADA"
	BAIXA    Urgencia = "BAIXA"
)

func UrgenciaFrom(nota int16) Urgencia {
	switch {
	case nota <= 3:
		return CRITICA
	case nota <= 6:
		return MODERADA
	default:
		return BAIXA
	}
}
