package proveedores

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Gemini struct {
	Clave  string
	Modelo string
}

func (g Gemini) Generar(ctx context.Context, mensaje string) (string, error) {
	if g.Clave == "" || g.Modelo == "" {
		return "", fmt.Errorf("Gemini no configurado")
	}

	cuerpo := map[string]interface{}{
		"contents": []interface{}{
			map[string]interface{}{
				"parts": []interface{}{
					map[string]string{"text": mensaje},
				},
			},
		},
		"generationConfig": map[string]interface{}{
			"temperature":     0.4,
			"maxOutputTokens": 1024,
		},
	}

	datos, err := json.Marshal(cuerpo)
	if err != nil {
		return "", err
	}

	direccion := "https://generativelanguage.googleapis.com/v1beta/models/" +
		url.PathEscape(g.Modelo) + ":generateContent"

	req, err := http.NewRequestWithContext(
		ctx, http.MethodPost, direccion, bytes.NewReader(datos),
	)
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", g.Clave)

	cliente := &http.Client{Timeout: 10 * time.Second}

	resp, err := cliente.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Gemini HTTP %d", resp.StatusCode)
	}

	var resultado struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&resultado); err != nil {
		return "", err
	}

	if len(resultado.Candidates) == 0 {
		return "", fmt.Errorf("Gemini sin respuesta")
	}

	var textos []string

	for _, parte := range resultado.Candidates[0].Content.Parts {
		textos = append(textos, parte.Text)
	}

	texto := strings.TrimSpace(strings.Join(textos, "\n"))

	if texto == "" {
		return "", fmt.Errorf("Gemini respuesta vacia")
	}

	return texto, nil
}
