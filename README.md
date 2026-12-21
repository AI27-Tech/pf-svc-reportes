# pf-svc-reportes

Módulo **`reportes`** de AI27 (capa de soporte). Responde preguntas analíticas y
agregadas sobre la operación y **no es dueño de ningún hecho** (reportes.md (a)):
mantiene un **modelo de lectura derivado** —proyecciones propias alimentadas por
los eventos versionados de sus productores (ADR 18, cerrado)— bajo su propio
esquema `reportes`, rol `svc_reportes` y compuerta de migración. Si una
proyección discrepa de su origen, **gana el origen** (reportes.md (e), (h) R5).

Estado: V1 con los dos reportes del dashboard y la proyección de alcance. Contrato
fijado en `pf-pkg-contracts` `v0.1.0-tracer.45` y plantilla `pf-pkg-platform-go`
`v0.1.9` (ver `go.mod`).

Vive en el deployable **`core`** (DEC-050). Es **consumidor terminal**: no
publica eventos, no tiene `outbox` ni relay. Arista entrante: solo desde `bff`.

## Superficie pública (`reportes.go`)

`New(Pools, Deps)` · `Routes(mux)` · `Workers()` · `Consultas() ConsultasAPI`
(00 "Forma de un módulo"). Un solo pool/rol: `svc_reportes` (ADR 18 §1).

## Rutas

`Routes(mux)` monta dos rutas, sin autenticación propia (la antepone `bff`):

- `GET /api/v1/reportes/viajes?desde&hasta&en_curso` (`reporteViajes`): sin
  `en_curso`, `desde` y `hasta` son obligatorios; con `en_curso=true` son
  opcionales.
- `GET /api/v1/reportes/estados` (`reporteEstados`).

`Consultas()` expone los mismos dos casos de uso en proceso (`ConsultasAPI`):
`ReporteViajes` y `ReporteEstados`.

## Aristas

- **`reportes → catalogos`** (`CatalogosPort`): lectura de dimensiones por lote y
  a una fecha (reportes.md (f)). El adaptador HTTP vive en
  `adapters/http/catalogos/`; el **en proceso** vive en `pf-svc-core`. El
  presupuesto de tiempo se exporta en `PresupuestoCatalogos` para que ambos
  adaptadores usen el mismo valor (I3).
- **`reportes → identidad`** (`RevocacionPort`, `AlcancesPort`): **restringida**
  a revocación (`listarRevocadas` + `obtenerSesion`, DEC-051) y al snapshot de
  alcances (`listarAlcances`, DEC-149 #20). No es dependencia de dominio sino de
  infraestructura de autorización. El adaptador HTTP de `AlcancesPort` vive en
  `adapters/http/identidad/`; el en proceso, en `pf-svc-core`.
- **No llama a `operacion` ni a `procesamiento`:** esos hechos llegan por evento.
  `arch-test` verifica estas aristas contra `reglas.yaml`.

## Proyecciones en V1

Tablas del esquema `reportes` (migraciones `0001`–`0004`):

| Proyección | Alimentada por | Notas |
|---|---|---|
| `hecho_viaje` | `viaje.creado`, `viaje.estado_cambiado`, `viaje.asignado`, `viaje.reasignado` | `unidades_ids` guarda la escolta tal como llega en el evento (0003) |
| `hecho_transicion` | `viaje.estado_cambiado` | |
| `hecho_condicion` | restringida a `INCIDENCIA` por CHECK | sin consumidor hoy: reportes no se suscribe a `viaje.condicion_*`, así que `SIN_SENAL` no se proyecta (DEC-166, fijado por prueba) |
| `inbox_evento` | todos los eventos de `viaje.*` | dedup por `evento_id` |
| `alcance_sujeto` (0004) | `alcance.cambiado` de `identidad` + snapshot `listarAlcances` | llave `idp_subject` (DEC-149 #20, #22) |

Consumidores durables (`Workers()`, solo con `Deps.Subscriber`): `reportes`
(eventos `viaje.*` de la tabla de arriba) y `reportes-alcance`. Sin bus la lista
va vacía.

## Alcance del dashboard (DEC-149)

`reporteViajes` y `reporteEstados` aplican el alcance por cliente de
`reportes.yaml` (`tracer.42`):

| Rol | Ve |
|---|---|
| `administrador` | todos los viajes |
| `monitorista`, `supervisor`, `coordinador` | los viajes de sus clientes efectivos |
| cualquier otro (`jefe_operativo`, `ejecutivo`, `reaccion`, …) y la audiencia Cliente | `403` |

- Los clientes efectivos salen de `reportes.alcance_sujeto`, buscados por el
  `sub` del token. Un sujeto sin fila no ve nada (falla cerrado).
- El filtro va en la consulta: filas, total, conteos por estado y frescura
  salen acotados.
- Los estados del viaje son los 10 de `tracer.45` (el viaje nace en `APROBADO`;
  `CANCELADO` pasó a `CANCELADO_POR_CLIENTE`). Las filas proyectadas con estados
  retirados (`SOLICITADO`, `RECHAZADO_*`, `CANCELADO`) no se migran; las bases dev/demo se reinician
  (DEC-148 #60). No hay datos de producción de V1.
- La proyección se mantiene con un consumidor durable propio
  (`reportes-alcance`). Con `Deps.Alcances`, la reconstrucción al arrancar
  (snapshot + cursor) lo envuelve y deja el worker not-ready hasta converger.

Toda consulta pasa por la **puerta única de presupuesto** (`internal/presupuesto`:
tiempo y memoria por consulta, cancelación, atribución de costo). Todo reporte
filtra por **tenant antes de agregar** (P9) y devuelve su **marca de frescura**
(reportes.md (i)) como parte del resultado.

## Correr local (standalone, I5)

```bash
SERVICE_NAME=reportes HTTP_ADDR=:8080 \
  DB_REPORTES_URL=postgres://svc_reportes@localhost/ai27 \
  CATALOGOS_BASE_URL=http://localhost:8081 \
  go run ./cmd/api

curl localhost:8080/health   # {"status":"ok"}
curl localhost:8080/ready    # {"status":"ok"} | 503
```

`cmd/api` no cablea bus ni migraciones: sirve `/health`, `/ready` y las dos rutas
sin workers. `REPORTES_TECHO_FRESCURA` (opcional, 60 s por defecto) es el retraso
a partir del cual un reporte se marca obsoleto; `HTTP_ADDR` (por defecto `:8080`)
y `SERVICE_NAME` vienen de `pf-pkg-platform-go/config`.

## Pruebas y CI

```bash
go build ./... && go vet ./... && go test ./...
```

Las pruebas de integración se saltan sin `REPORTES_TEST_DB` (DSN de una base
**efímera** con privilegios para crear roles y esquemas, `internal/dbtest`). El CI
(`.github/workflows/ci.yml`, Go 1.27) corre build, vet, test y `arch-test`
(`pf-pkg-platform-go/tools/arch-test`). Los repos `AI27-Tech/*` son privados: en
local, `GOPRIVATE=github.com/AI27-Tech/*`.

Trabajo local multi-repo: un `go.work` **no versionado** en `repos/` (00 regla 7).
Este repo no lo crea ni lo referencia.

## Ramas

`pf-rep-m` (main) / `pf-rep-d` (desarrollo) / `pf-rep-q` (QA), según
`docs/arquitectura/repo-convention.md`. Se trabaja en `pf-rep-d`.

## Pendiente (sin implementar, contrato primero)

Lo que falta no se inventa: su paquete es un `doc.go` con `TODO` y se reporta.

| Superficie | Estado |
|---|---|
| `GET /api/v1/reportes/cumplimiento` (R4) | Sin ruta ni tipos. Su alcance V1 no está definido (ADR 4, diferido a V2): preguntar a Producto antes de contratar |
| `GET /api/v1/reportes/flota` (R5) | Sin ruta ni tipos |
| `POST/GET /api/v1/exportaciones` (R6) | Sin ruta ni tabla; exportación masiva fuera de V1 (DEC-023/036). `internal/exportacion/doc.go` |
| `dim_catalogo` (R8, R11) | Sin tabla ni consumidor: falta `catalogo.actualizado` con `reportes` como consumidor y con versión, y la lectura de `catalogos` por lote. `internal/dimcatalogo/doc.go` |
| `hecho_entrega` (R9) | Sin tabla ni consumidor: faltan los eventos de entrega de `mensajeria`. `internal/entrega/doc.go` |
| Reconstrucción (R12, ADR 30) | Sin consumo de reconstrucción; el `reconciliador` es un esqueleto. `internal/reconciliador/doc.go` |
| Consumidor de `sesion.revocada` | La proyección de tombstones existe en `internal/revocacion`, pero `New` no la cablea ni usa `Deps.Revocacion` (DEC-057) |

Discrepancia reportada, no resuelta: E6-T2 menciona "estadías" en
`hecho_condicion`, pero no son un valor de `condicion_viaje` en el contrato; solo
se materializa `INCIDENCIA`.

## En espera de ADR 32

- **Adaptador real del broker V1** (suscripción durable de proyecciones y de
  `sesion.revocada`): en desarrollo se usará `bus/memory` de `pf-pkg-platform-go`;
  no se elige producto aquí (DEC-062).
- **Manifiestos de despliegue** del orquestador on-premise: fuera de alcance de
  este repo.

## Dependencias de reconstrucción (ADR 30)

La fuente canónica de la reconstrucción es el productor: `operacion` (E1-T9) para
viaje, transiciones, asignaciones y condiciones; `catalogos` (E5-T5) para
versiones y vigencias de `dim_catalogo`. Hasta que sus contratos de corrida
existan (R12), `reportes` no implementa consumo de reconstrucción.
