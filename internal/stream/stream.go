package stream

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// Event é um evento recebido via SSE do humancli-server.
type Event struct {
	Type      string `json:"type"`
	Tool      string `json:"tool,omitempty"`
	Output    any    `json:"output,omitempty"`
	Error     string `json:"error,omitempty"`
	Message   string `json:"message,omitempty"`
	Iteration int    `json:"iteration,omitempty"`
}

// Client envia mensagens ao humancli-server e recebe eventos SSE.
type Client struct {
	serverURL string
	apiKey    string
	sessionID string
}

// New cria um Client configurado.
func New(serverURL, apiKey, sessionID string) *Client {
	return &Client{
		serverURL: strings.TrimRight(serverURL, "/"),
		apiKey:    apiKey,
		sessionID: sessionID,
	}
}

// Send envia a mensagem ao servidor e chama onEvent para cada evento recebido.
// Bloqueia até o stream encerrar (evento "final" ou "error") ou a conexão fechar.
func (c *Client) Send(message string, onEvent func(Event)) error {
	body, err := json.Marshal(map[string]string{
		"session_id": c.sessionID,
		"message":    message,
	})
	if err != nil {
		return fmt.Errorf("falha ao serializar mensagem: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, c.serverURL+"/v1/stream", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("falha ao criar request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", c.apiKey)
	req.Header.Set("Accept", "text/event-stream")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("falha ao conectar ao servidor: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return fmt.Errorf("API key inválida. Verifique humancli init")
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("servidor retornou status %d", resp.StatusCode)
	}

	// lê eventos SSE linha a linha
	// formato: "data: {...json...}\n\n"
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()

		if !strings.HasPrefix(line, "data: ") {
			continue
		}

		data := strings.TrimPrefix(line, "data: ")
		var event Event
		if err := json.Unmarshal([]byte(data), &event); err != nil {
			continue
		}

		onEvent(event)

		// encerra após o evento final
		if event.Type == "final" || event.Type == "error" {
			break
		}
	}

	return scanner.Err()
}

// Health verifica se o humancli-server está rodando e acessível.
// Bate em GET /health e retorna true se o status for "ok".
func (c *Client) Health() (bool, string, error) {
	req, err := http.NewRequest(http.MethodGet, c.serverURL+"/health", nil)
	if err != nil {
		return false, "", fmt.Errorf("falha ao criar request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false, "", fmt.Errorf("servidor inacessível em %s", c.serverURL)
	}
	defer resp.Body.Close()

	var result struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return false, "", fmt.Errorf("resposta inválida do servidor")
	}

	return result.Status == "ok", result.Status, nil
}
