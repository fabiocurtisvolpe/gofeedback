package model

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Avaliacao struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey;column:id"`
	Descricao string    `gorm:"type:varchar(2000);not null;column:descricao"`
	Nota      int16     `gorm:"type:int2;not null;column:nota"`
	Urgencia  Urgencia  `gorm:"type:urgencia_enum;not null;column:urgencia"`
	DataEnvio time.Time `gorm:"type:timestamp;default:now();not null;column:data_envio"`
}

// TableName Configura o nome da tabela no banco de dados
func (*Avaliacao) TableName() string {
	return "avaliacoes"
}

func (a *Avaliacao) BeforeCreate(tx *gorm.DB) error {

	if a.Nota < 0 || a.Nota > 10 {
		return fmt.Errorf("nota inválida")
	}
	a.Urgencia = UrgenciaFrom(a.Nota)
	return nil
}
