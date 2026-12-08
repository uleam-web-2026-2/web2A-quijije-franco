package reportes

import (
	"context"
	"encoding/json"
	"math"
	"net/http"

	"github.com/graphql-go/graphql"
	"github.com/graphql-go/graphql/language/ast"
	"github.com/graphql-go/graphql/language/parser"
	"github.com/graphql-go/graphql/language/source"

	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/auth"
	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/reservas"
)

const MaxProfundidad = 8
const MaxCampos = 100

type Peticion struct {
	Query         string                 `json:"query"`
	Variables     map[string]interface{} `json:"variables"`
	OperationName string                 `json:"operationName"`
}

func profundidadValida(
	conjunto *ast.SelectionSet,
	nivel int,
	campos *int,
) bool {
	if conjunto == nil {
		return true
	}

	if nivel > MaxProfundidad {
		return false
	}

	for _, seleccion := range conjunto.Selections {
		*campos = *campos + 1

		if *campos > MaxCampos {
			return false
		}

		switch nodo := seleccion.(type) {
		case *ast.Field:
			if !profundidadValida(
				nodo.SelectionSet,
				nivel+1,
				campos,
			) {
				return false
			}

		case *ast.InlineFragment:
			if !profundidadValida(
				nodo.SelectionSet,
				nivel+1,
				campos,
			) {
				return false
			}

		default:
			return false
		}
	}

	return true
}

func errorGraphQL(
	w http.ResponseWriter,
	estado int,
	mensaje string,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(estado)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"errors": []map[string]string{
			{"message": mensaje},
		},
	})
}

func redondear(valor float64) float64 {
	return math.Round(valor*100) / 100
}

func Manejador(servicio reservas.Servicio) http.HandlerFunc {

	resumen := graphql.NewObject(graphql.ObjectConfig{
		Name: "ResumenReservas",
		Fields: graphql.Fields{
			"total":       &graphql.Field{Type: graphql.Int},
			"pendientes":  &graphql.Field{Type: graphql.Int},
			"confirmadas": &graphql.Field{Type: graphql.Int},
			"pagadas":     &graphql.Field{Type: graphql.Int},
			"canceladas":  &graphql.Field{Type: graphql.Int},
			"completadas": &graphql.Field{Type: graphql.Int},
		},
	})

	financiero := graphql.NewObject(graphql.ObjectConfig{
		Name: "ResumenFinanciero",
		Fields: graphql.Fields{
			"reservasPagadas":        &graphql.Field{Type: graphql.Int},
			"montoAcordado":          &graphql.Field{Type: graphql.Float},
			"comisionAcordada":       &graphql.Field{Type: graphql.Float},
			"montoProveedorAcordado": &graphql.Field{Type: graphql.Float},
		},
	})

	pagosPorMetodo := graphql.NewObject(graphql.ObjectConfig{
		Name: "ResumenPagosPorMetodo",
		Fields: graphql.Fields{
			"tarjeta":  &graphql.Field{Type: graphql.Int},
			"efectivo": &graphql.Field{Type: graphql.Int},
			"deuna":    &graphql.Field{Type: graphql.Int},
		},
	})

	raiz := graphql.NewObject(graphql.ObjectConfig{
		Name: "Query",
		Fields: graphql.Fields{

			"resumenPagosPorMetodo": &graphql.Field{
				Type: pagosPorMetodo,
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					repo, ok := servicio.Repo.(interface {
						ResumenPorMetodo(context.Context) (map[string]int, error)
					})

					if !ok {
						return map[string]int{
							"tarjeta":  0,
							"efectivo": 0,
							"deuna":    0,
						}, nil
					}

					return repo.ResumenPorMetodo(p.Context)
				},
			},

			"resumenReservas": &graphql.Field{
				Type: resumen,

				Resolve: func(p graphql.ResolveParams) (interface{}, error) {

					resultado := map[string]int{
						"total":       0,
						"pendientes":  0,
						"confirmadas": 0,
						"pagadas":     0,
						"canceladas":  0,
						"completadas": 0,
					}

					actor := reservas.Actor{
						Rol: "admin",
					}

					for _, r := range servicio.ListarPorActor(actor) {
						resultado["total"]++

						switch r.Estado {
						case "pendiente":
							resultado["pendientes"]++
						case "confirmada":
							resultado["confirmadas"]++
						case "pagada":
							resultado["pagadas"]++
						case "cancelada":
							resultado["canceladas"]++
						case "completada":
							resultado["completadas"]++
						}
					}

					salida := make(map[string]interface{})

					for clave, valor := range resultado {
						salida[clave] = valor
					}

					return salida, nil
				},
			},

			"resumenFinanciero": &graphql.Field{
				Type: financiero,

				Resolve: func(p graphql.ResolveParams) (interface{}, error) {

					cantidad := 0
					monto := 0.0
					comision := 0.0
					proveedor := 0.0

					actor := reservas.Actor{
						Rol: "admin",
					}

					for _, r := range servicio.ListarPorActor(actor) {
						if r.Estado != "pagada" {
							continue
						}

						cantidad++
						monto += r.MontoAcordado
						comision += r.ComisionApp
						proveedor += r.MontoProveedor
					}

					return map[string]interface{}{
						"reservasPagadas":        cantidad,
						"montoAcordado":          redondear(monto),
						"comisionAcordada":       redondear(comision),
						"montoProveedorAcordado": redondear(proveedor),
					}, nil
				},
			},
		},
	})

	esquema, err := graphql.NewSchema(graphql.SchemaConfig{
		Query: raiz,
	})

	if err != nil {
		panic(err)
	}

	return func(w http.ResponseWriter, r *http.Request) {

		claims := auth.ClaimsFrom(r)

		if claims == nil || claims.UsuarioID == 0 {
			errorGraphQL(w, 401, "autenticacion requerida")
			return
		}

		if claims.Rol != "admin" {
			errorGraphQL(w, 403, "acceso prohibido")
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, 16384)

		var peticion Peticion

		if err := json.NewDecoder(r.Body).Decode(&peticion); err != nil {
			errorGraphQL(w, 400, "peticion invalida")
			return
		}

		documento, err := parser.Parse(parser.ParseParams{
			Source: source.NewSource(&source.Source{
				Body: []byte(peticion.Query),
				Name: "GraphQL",
			}),
		})

		if err != nil {
			errorGraphQL(w, 400, "consulta GraphQL invalida")
			return
		}

		campos := 0

		for _, definicion := range documento.Definitions {

			operacion, ok := definicion.(*ast.OperationDefinition)

			if !ok {
				errorGraphQL(w, 400, "fragmentos nombrados no permitidos")
				return
			}

			if !profundidadValida(
				operacion.SelectionSet,
				1,
				&campos,
			) {
				errorGraphQL(w, 400, "limite de profundidad o complejidad superado")
				return
			}
		}

		resultado := graphql.Do(graphql.Params{
			Schema:         esquema,
			RequestString:  peticion.Query,
			VariableValues: peticion.Variables,
			OperationName:  peticion.OperationName,
			Context:        r.Context(),
		})

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resultado)
	}
}
