package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const configFile = "config.json"

// Config armazena as configurações do humancli-client.
type Config struct {
	// ServerURL é a URL base do humancli-server.
	// Exemplo: http://localhost:8081
	ServerURL string `json:"server_url"`

	// APIKey é a chave de autenticação (header X-API-Key).
	APIKey string `json:"api_key"`

	// SessionID identifica a conversa atual.
	// Reutilizado entre comandos para o agente lembrar o contexto.
	SessionID string `json:"session_id"`
}

// Load carrega a config de ~/.humancli/config.json.
func Load() (*Config, error) {
	path, err := configPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("config não encontrada. Execute: humancli init")
		}
		return nil, fmt.Errorf("falha ao ler config: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("config inválida: %w", err)
	}

	if cfg.ServerURL == "" {
		return nil, fmt.Errorf("server_url não configurado. Execute: humancli init")
	}
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("api_key não configurado. Execute: humancli init")
	}

	return &cfg, nil
}

// Save persiste a config em ~/.humancli/config.json.
func Save(cfg *Config) error {
	path, err := configPath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return fmt.Errorf("falha ao criar diretório de config: %w", err)
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0600)
}

// Dir retorna o diretório ~/.humancli.
func Dir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("falha ao obter home dir: %w", err)
	}
	return filepath.Join(home, ".humancli"), nil
}

func configPath() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, configFile), nil
}
