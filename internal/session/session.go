package session

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const sessionFile = "session_id"

// Current retorna o session_id ativo.
// Se não existir, gera um novo e persiste em ~/.humancli/session_id.
func Current() (string, error) {
	path, err := sessionPath()
	if err != nil {
		return "", err
	}

	data, err := os.ReadFile(path)
	if err == nil {
		id := strings.TrimSpace(string(data))
		if id != "" {
			return id, nil
		}
	}

	return New()
}

// New gera um novo session_id, persiste e retorna.
// Chame para iniciar uma nova conversa do zero.
func New() (string, error) {
	id, err := generateID()
	if err != nil {
		return "", err
	}

	path, err := sessionPath()
	if err != nil {
		return "", err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return "", fmt.Errorf("falha ao criar diretório: %w", err)
	}

	if err := os.WriteFile(path, []byte(id), 0600); err != nil {
		return "", fmt.Errorf("falha ao salvar session_id: %w", err)
	}

	return id, nil
}

// Clear apaga o session_id atual, forçando uma nova conversa no próximo comando.
func Clear() error {
	path, err := sessionPath()
	if err != nil {
		return err
	}
	return os.Remove(path)
}

func generateID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "cli-" + hex.EncodeToString(b), nil
}

func sessionPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".humancli", sessionFile), nil
}
