//go:build !solution

package telegram

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const apiURL = "https://api.telegram.org/bot%s/%s"

// HTTPClient реализует Client через HTTP API Telegram.
type HTTPClient struct {
	token      string
	httpClient *http.Client
}

// NewHTTPClient создаёт нового HTTP клиента Telegram.
func NewHTTPClient(token string) *HTTPClient {
	return &HTTPClient{
		token:      token,
		httpClient: &http.Client{},
	}
}

// SendMessage отправляет сообщение.
func (c *HTTPClient) SendMessage(chatID int64, text string, opts *SendOptions) (*Message, error) {
	panic("not implemented")
}

// EditMessage редактирует сообщение.
func (c *HTTPClient) EditMessage(chatID int64, messageID int, text string, opts *SendOptions) error {
	panic("not implemented")
}

// DeleteMessage удаляет сообщение.
func (c *HTTPClient) DeleteMessage(chatID int64, messageID int) error {
	panic("not implemented")
}

// AnswerCallback отвечает на callback query.
func (c *HTTPClient) AnswerCallback(callbackID string, text string) error {
	panic("not implemented")
}

// GetUpdates получает обновления.
func (c *HTTPClient) GetUpdates(offset int, timeout int) ([]Update, error) {
	panic("not implemented")
}

// GetFile получает информацию о файле.
func (c *HTTPClient) GetFile(fileID string) (string, error) {
	panic("not implemented")
}

// DownloadFile скачивает файл.
func (c *HTTPClient) DownloadFile(filePath string) ([]byte, error) {
	panic("not implemented")
}

// SendDocument отправляет файл как документ.
func (c *HTTPClient) SendDocument(chatID int64, fileName string, data []byte) error {
	panic("not implemented")
}

// doRequest выполняет запрос к Telegram API.
func (c *HTTPClient) doRequest(method string, params map[string]interface{}) (json.RawMessage, error) {
	url := fmt.Sprintf(apiURL, c.token, method)

	body, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result struct {
		OK     bool            `json:"ok"`
		Result json.RawMessage `json:"result"`
		Error  string          `json:"description"`
	}

	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	if !result.OK {
		return nil, fmt.Errorf("telegram api error: %s", result.Error)
	}

	return result.Result, nil
}
