package dto

type NotificationRequest struct {
	Descricao string `json:"descricao"`
	Urgencia  string `json:"urgencia"`
	DataEnvio string `json:"dataEnvio"`
}
