package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"gofeedback/internal/dto"
	"io"
	"net/http"
	"time"
)

type NotificationClient struct {
	FunctionURL string
	ApiKey      string
	HttpClient  *http.Client
}

func NewNotificationClient(functionUrl, apiKey string) *NotificationClient {
	return &NotificationClient{
		FunctionURL: functionUrl,
		ApiKey:      apiKey,
		HttpClient:  &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *NotificationClient) NotifyUrgent(req dto.NotificationRequest) (string, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return "", err
	}

	httpReq, err := http.NewRequest("POST", c.FunctionURL, bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-functions-key", c.ApiKey)

	resp, err := c.HttpClient.Do(httpReq)
	if err != nil {
		return "", err
	}

	defer closeBody(resp.Body)

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("erro da Azure Function: %s", resp.Status)
	}

	var responseBody bytes.Buffer
	if _, err := responseBody.ReadFrom(resp.Body); err != nil {
		return "", fmt.Errorf("erro ao ler resposta da Azure Function: %w", err)
	}

	return responseBody.String(), nil
}

func closeBody(body io.Closer) {
	if err := body.Close(); err != nil {
		fmt.Println("erro ao fechar body:", err)
	}
}
