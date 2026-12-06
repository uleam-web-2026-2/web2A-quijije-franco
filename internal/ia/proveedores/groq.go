package proveedores

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Groq struct {
	Clave  string
	Modelo string
}

func (g Groq) Generar(ctx context.Context, mensaje string) (string, error) {
	if g.Clave == "" || g.Modelo == "" {
		return "", fmt.Errorf("Groq no configurado")
	}

	cuerpo := map[string]interface{}{
		"model": g.Modelo,
		"messages": []map[string]string{
			{
				"role":    "user",
				"content": mensaje,
			},
		},
		"temperature":           0.4,
		"max_completion_tokens": 2048,
		"reasoning_effort":      "low",
	}

	datos, err := json.Marshal(cuerpo)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		"https://api.groq.com/openai/v1/chat/completions",
		bytes.NewReader(datos),
	)
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+g.Clave)

	cliente := &http.Client{Timeout: 10 * time.Second}

	resp, err := cliente.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Groq HTTP %d", resp.StatusCode)
	}

	var resultado struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&resultado); err != nil {
		return "", err
	}

	if len(resultado.Choices) == 0 {
		return "", fmt.Errorf("Groq sin respuesta")
	}

	texto := strings.TrimSpace(resultado.Choices[0].Message.Content)

	if texto == "" {
		return "", fmt.Errorf("Groq respuesta vacia")
	}

	return texto, nil
}
