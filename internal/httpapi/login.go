package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/auth"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/respuesta"
	"golang.org/x/crypto/bcrypt"
)

type Account struct {
	ID                    uint
	Correo, Password, Rol string
}

type LoginHandler struct {
	Auth     *auth.Service
	Accounts map[string]Account
	DB       *sql.DB
}

func (h LoginHandler) BuscarCuenta(ctx context.Context, correo string) (Account, bool, error) {
	if h.DB != nil {
		var a Account

		err := h.DB.QueryRowContext(ctx, `
            SELECT usuario_id, correo, password, rol
            FROM usuarios
            WHERE correo = $1
        `, correo).Scan(
			&a.ID,
			&a.Correo,
			&a.Password,
			&a.Rol,
		)

		if errors.Is(err, sql.ErrNoRows) {
			return Account{}, false, nil
		}

		if err != nil {
			return Account{}, false, err
		}

		return a, true, nil
	}

	a, ok := h.Accounts[correo]
	return a, ok, nil
}

func (h LoginHandler) Login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Correo   string `json:"correo"`
		Password string `json:"password"`
	}

	if json.NewDecoder(r.Body).Decode(&in) != nil {
		respuesta.Error(w, 400, "cuerpo_malformado", "JSON invalido")
		return
	}

	correo := strings.ToLower(strings.TrimSpace(in.Correo))

	a, ok, err := h.BuscarCuenta(r.Context(), correo)

	if err != nil {
		log.Printf("Error consultando usuario: %v", err)
		respuesta.Error(w, 500, "error_interno", "No se pudo consultar el usuario")
		return
	}

	if !ok || bcrypt.CompareHashAndPassword(
		[]byte(a.Password),
		[]byte(in.Password),
	) != nil {
		respuesta.Error(w, 401, "credenciales_invalidas", "Correo o contrasena incorrectos")
		return
	}

	t, e := h.Auth.Token(a.ID, a.Rol)

	if e != nil {
		respuesta.Error(w, 500, "error_interno", "No se pudo crear token")
		return
	}

	respuesta.Exito(w, 200, map[string]string{
		"token": t,
		"rol":   a.Rol,
	})
}
