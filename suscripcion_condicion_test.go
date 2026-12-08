package reportes

import (
	"strings"
	"testing"
)

// TestSuscripcionNoIncluyeCondiciones fija que reportes no se suscribe a
// viaje.condicion_abierta/_cerrada. Con SIN_SENAL (DEC-166, operacion v0.1.26)
// esos eventos ya tienen productor; hecho_condicion solo admite INCIDENCIA
// (CHECK en 0001_init.sql) y el adaptador rechaza tipos sin proyección, así que
// suscribirlos sin filtrar por tipo de condición contaminaría o trabaría el consumidor.
func TestSuscripcionNoIncluyeCondiciones(t *testing.T) {
	for _, tipo := range tiposViajeConProductor {
		if strings.HasPrefix(tipo, "viaje.condicion_") {
			t.Fatalf("%s está suscrito: habría que filtrar SIN_SENAL antes de proyectar", tipo)
		}
	}
}
