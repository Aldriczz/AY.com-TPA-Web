package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"

	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"go.uber.org/zap"
)

type SpamDetectionClient struct {
	httpClient *http.Client
	baseURL	string
	logger utils.Logger
}

func NewSpamDetectionClient(baseURL string, logger utils.Logger) *SpamDetectionClient {
	return &SpamDetectionClient{
		httpClient: &http.Client{},
		baseURL:    baseURL,
		logger: logger,
	}
}


func (c *SpamDetectionClient) DetectSpam(text string) (bool, error) {
	requestBody := map[string]string{"message": text}
    jsonBody, err := json.Marshal(requestBody)
	if err != nil {
        return false, err
    }

    resp, err := c.httpClient.Post(
        c.baseURL+"/predict",
        "application/json",
        bytes.NewBuffer(jsonBody),
    )
	if err != nil {
        return false, err
    }
    defer resp.Body.Close()
	var result struct {
        Prediction string `json:"prediction"`
		Probability float64 `json:"probability"`
		Message string `json:"message"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return false, err
    }
	if result.Prediction == "spam" {
		return true, nil
	}
	c.logger.Info("Spam detection result", zap.String("Prediction", result.Prediction) )

    return false, nil
}