package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/respuesta"
	"golang.org/x/crypto/bcrypt"
)

func (h LoginHandler) Registrar(w http.ResponseWriter, r *http.Request) {
	if h.DB == nil {
		respuesta.Error(w, 503, "no_disponible", "Registro no disponible")
		return
	}

	var in struct {
		Nombre   string `json:"nombre"`
		Correo   string `json:"correo"`
		Password string `json:"password"`
		Origen   string `json:"origen"`
		Llegada  string `json:"llegada"`
	}

	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	if json.NewDecoder(r.Body).Decode(&in) != nil {
		respuesta.Error(w, 400, "json_invalido", "Datos invalidos")
		return
	}

	in.Nombre = strings.TrimSpace(in.Nombre)
	in.Correo = strings.ToLower(strings.TrimSpace(in.Correo))

	correo, err := mail.ParseAddress(in.Correo)

	if err != nil || correo.Address != in.Correo ||
		len(in.Nombre) < 3 || len(in.Nombre) > 100 ||
		len(in.Correo) > 254 ||
		len(in.Password) < 8 || len(in.Password) > 72 {
		respuesta.Error(w, 422, "datos_invalidos", "Revisa los datos ingresados")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		respuesta.Error(w, 500, "error_interno", "No se pudo registrar")
		return
	}

	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		respuesta.Error(w, 500, "error_interno", "No se pudo registrar")
		return
	}
	defer tx.Rollback()

	var id uint

	err = tx.QueryRowContext(r.Context(), `
        INSERT INTO usuarios(nombre, correo, password, rol)
        VALUES($1,$2,$3,'cliente')
        RETURNING usuario_id
    `, in.Nombre, in.Correo, string(hash)).Scan(&id)

	if err == nil {
		_, err = tx.ExecContext(r.Context(), `
            INSERT INTO clientes(usuario_id, cedula, telefono)
            VALUES($1,NULL,NULL)
        `, id)
	}

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			respuesta.Error(w, 409, "duplicado", "Correo ya registrado")
			return
		}
		respuesta.Error(w, 500, "error_interno", "No se pudo registrar")
		return
	}

	origen := strings.ToLower(strings.TrimSpace(in.Origen))
	switch origen {
	case "instagram", "facebook", "tiktok", "linkedin":
	default:
		origen = "directo"
	}

	llegada, e := time.Parse(time.RFC3339, in.Llegada)
	if e != nil || llegada.After(time.Now()) || llegada.Before(time.Now().Add(-30*24*time.Hour)) {
		llegada = time.Now()
	}

	if _, err := tx.ExecContext(r.Context(), `
                INSERT INTO eventos_conversion(usuario_id, origen, llegada_en)
                VALUES($1,$2,$3)
        `, id, origen, llegada); err != nil {
		respuesta.Error(w, 500, "error_interno", "No se pudo completar el registro")
		return
	}

	if tx.Commit() != nil {
		respuesta.Error(w, 500, "error_interno", "No se pudo completar el registro")
		return
	}

	respuesta.Exito(w, 201, map[string]any{
		"usuario_id": id,
		"rol":        "cliente",
		"mensaje":    "Cuenta creada correctamente",
	})
}
