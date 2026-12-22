# CHANGELOG

## 2026-12-21 18:40 — README al estado real de `pf-rep-d`

**Resumen:** el README seguía con las brechas contra `tracer.3` y decía que las rutas de reporte no se montaban. Se alinea con el código. Solo documentación.

**Cambios:**
- Agrega las rutas `/reportes/viajes` y `/reportes/estados` y `Consultas()`, y fija `tracer.45` y plataforma `v0.1.9`.
- Corrige las proyecciones (consumidores `reportes` y `reportes-alcance`, `SIN_SENAL` fuera de `hecho_condicion`) y los 10 estados del viaje.
- Reemplaza la tabla de brechas por los pendientes vigentes (R4, R5, R6, R8, R9, R11, R12) y agrega pruebas y CI (`REPORTES_TEST_DB`, `REPORTES_TECHO_FRESCURA`).

**Archivos modificados:** `README.md`, `CHANGELOG.md`

## 2026-12-08 11:28 — Prueba: reportes no se suscribe a `viaje.condicion_*` (SIN_SENAL, DEC-166)

**Resumen:** nueva prueba que fija que `tiposViajeConProductor` no incluye `viaje.condicion_abierta` ni `viaje.condicion_cerrada`. Con `SIN_SENAL` (DEC-166, `operacion` v0.1.26) esos eventos ya tienen productor; `hecho_condicion` solo admite `INCIDENCIA` (CHECK) y el adaptador rechaza tipos sin proyección, así que `SIN_SENAL` no se proyecta ni contamina reportes. Sin cambio de comportamiento.\n\n**Archivos:** `suscripcion_condicion_test.go` (nuevo).

## 2026-11-20 14:04 — adopta `tracer.45`: estados del viaje sin la solicitud (ADR 38)

**Para quién:** el panel interno y el `bff`, que consumen `reporteViajes` y `reporteEstados`. Con `tracer.45` el viaje ya no pasa por `SOLICITADO`, `RECHAZADO_POR_AI27` ni `RECHAZADO_POR_CLIENTE`, y `CANCELADO` se llama `CANCELADO_POR_CLIENTE`. Los reportes devuelven el `estado` tal como llega en `viaje.estado_cambiado`, así que ese es el nombre que verán los consumidores.

**Resumen:** sube el pin de contratos (`.42` → `.45`, pasa por `.43` y `.44`, aditivos) y retira la regla "pasó por `APROBADO`" del alcance de monitoreo: todo viaje nace en `APROBADO`, así que ya no filtraba nada.

**Cambios:**
- `go.mod`/`go.sum`: `pf-pkg-contracts` `tracer.42` → `tracer.45`. `go build ./...` compila sin cambios de código (§8: sin renombres de constantes Go; el enum de estados se consume por `estados.EstadosViaje`).
- `internal/proyecciones/proyecciones.go`: se elimina `pasoPorAprobadoSQL` y su uso en `Viajes`, `Estados` y `frescura`; el alcance filtra solo por `cliente_id`. Se actualizan los comentarios.
- `internal/alcance/regla.go`, `reportes.go`, `README.md`: texto del alcance sin "que pasaron por `APROBADO`".
- Pruebas: `internal/proyecciones/en_curso_test.go` (nuevo: `CANCELADO_POR_CLIENTE` es terminal y los estados retirados no cuentan «en curso»); `internal/proyeccionpg/adaptador_integration_test.go` (un `viaje.estado_cambiado` a `CANCELADO_POR_CLIENTE` llega a `hecho_viaje`; el viaje nace en `APROBADO`); `reportes_integration_test.go` y `alcance_integration_test.go` (fixtures con los estados nuevos; el filtro «en curso» excluye `CANCELADO_POR_CLIENTE`); `internal/proyecciones/proyecciones_integration_test.go` y `migrations/grants_integration_test.go` (fixtures).

**Datos existentes (DEC-148 #60):** no hay migración de datos. Las bases dev/demo con filas de V1 en `hecho_viaje`/`hecho_transicion` con `SOLICITADO`, `RECHAZADO_*` o `CANCELADO` se **reinician**; no hay datos de producción de V1 que preservar (DEC-148 #7). Sin reinicio, un monitorista vería esas filas en el dashboard de su cliente y `CANCELADO` no contaría como terminal en «en curso». El SQL borrador de limpieza que se discutió en el PR #34 queda solo como alternativa documentada y no se ejecuta ni se versiona en `migrations/`.

## 2026-11-18 12:58 — alcance del dashboard por cliente (DEC-149, `tracer.42`)

**Para quién:** el panel interno y el `bff`, que consumen `reporteViajes` y `reporteEstados`; y `pf-svc-core`, que debe cablear la proyección. El administrador ve lo mismo que antes. Monitorista, supervisor y coordinador ven solo los viajes de sus clientes efectivos que pasaron por `APROBADO`. **Cambia para `jefe_operativo`, `ejecutivo` y `reaccion`:** antes leían todo como audiencia Interno; ahora reciben `403 prohibido`, como fija `reportes.yaml` de `tracer.42` ("Otro rol responde 403") y la tabla de DEC-149 #8.

**Resumen:** `reportes` proyecta `alcance.cambiado` de `identidad` en `reportes.alcance_sujeto`, indexado por `idp_subject` (DEC-149 #20, #22), y lo reconstruye al arrancar con `identidad.listarAlcances` (snapshot + cursor, ADR 26). Las dos lecturas filtran en SQL por `hecho_viaje.cliente_id` y por paso por `APROBADO`, así que filas, total, conteos por estado y frescura salen acotados.

**Reglas aplicadas:**
- Ámbito por rol (`internal/alcance/regla.go`): `administrador` todo; `monitorista`, `supervisor`, `coordinador` por clientes; cualquier otro rol interno `403`. La audiencia Cliente sigue en `403` y sin claims `401`.
- Los clientes efectivos se buscan con el `sub` del token (`claims.Subject`). Un sujeto sin fila, o con conjunto vacío, no ve nada (falla cerrado). Un error de base se propaga como error, nunca como "todos".
- "Pasó por `APROBADO`" pide evidencia positiva: `estado_actual = 'APROBADO'` o una transición de `hecho_transicion` que entra o sale de `APROBADO`. Cubre el viaje que nace en `APROBADO` (DEC-026) y excluye `SOLICITADO`, `RECHAZADO_POR_AI27` y la cancelación desde `SOLICITADO`.
- La frescura (`proyeccion_al`) se calcula sobre los viajes visibles, igual que las filas.
- `reportes` no tiene recurso por viaje: el `404` fuera de alcance del contrato no aplica aquí.

**Proyección:**
- Consumidor durable propio `reportes-alcance` (superficie amplia, solo `alcance.cambiado`). Cada evento es el conjunto completo: reentregas y desorden convergen por `cambiado_en`. Un payload sin `idp_subject`, sin `cambiado_en` o con ids que no son UUID se registra en log (sin payload) y se acusa sin aplicar.
- Con `Deps.Alcances`, el worker se envuelve en la reconstrucción: suscribe, carga el snapshot (vacía a los sujetos ausentes, sin `DELETE`), aplica la continuación del cursor (un item vacío quita al sujeto) y queda not-ready hasta converger.

**Cambios:**
- `go.mod`/`go.sum`: `pf-pkg-contracts` `tracer.36` → `tracer.42`. Sin renombres de enum (§8). `github.com/google/uuid` pasa a dependencia directa.
- `migrations/reportes/0004_alcance_sujeto.sql`: tabla `reportes.alcance_sujeto` con `SELECT, INSERT, UPDATE` para `svc_reportes`; sin `DELETE`.
- `internal/alcance/`: regla de rol, proyección, consumidor y reconstrucción.
- `internal/proyecciones/proyecciones.go`: `Viajes`, `Estados` y la frescura reciben `*Alcance` (nil no acota).
- `reportes.go`: `autorizarLectura` devuelve el ámbito; `acotar` resuelve los clientes después de validar los parámetros. `Deps.Alcances`, suscripción y `Workers()`.
- `ports.go`: `AlcancesPort` (`listarAlcances`). `adapters/http/identidad/`: su adaptador HTTP.
- `README.md` y comentario de `ci.yml`: arista a `identidad` ampliada a `listarAlcances`; tabla de alcance.
- Pruebas: `internal/alcance/regla_test.go` (tabla de roles; parseo del evento, incluido payload sin `idp_subject`), `alcance_integration_test.go` (proyección desde evento, reconstrucción con snapshot + cursor, filtro por rol en las dos rutas y la fachada), `workers_test.go` (dos consumidores; not-ready con `Alcances`), `reportes_test.go` (403 de roles internos sin dashboard), `migrations/grants_integration_test.go` (grants de `alcance_sujeto`). `reportes_integration_test.go` usa `administrador` para "Interno ve todos". `proyecciones_integration_test.go` pasa `nil` de alcance.

**Para `pf-svc-core`:** pasar `Deps.Alcances` (sub-fachada `Alcances()` de `identidad`) y arrancar el worker `reportes-alcance` con su readiness; subir el pin de `pf-svc-reportes`. La regla `restricted_edges` de `reglas.yaml` en `pf-pkg-platform-go` debe listar `listarAlcances`.

**Verificación:** `gofmt -l .` vacío; `go vet ./...`; `go build ./...` y `go build ./cmd/api`; `go test ./...` sin BD y con `REPORTES_TEST_DB` contra Postgres 17 (0 saltadas); `go test -race` del paquete raíz y de `internal/alcance`; `arch-test@v0.1.1` OK. Comprobé que las pruebas detectan un filtro roto: quitar el paso por `APROBADO` o el filtro de cliente hace fallar `TestAlcanceFiltraDashboard`, y dejar ganar a un evento atrasado hace fallar `TestAlcanceProyeccionDesdeEvento`.

**Archivos modificados:**
- `go.mod`, `go.sum`, `ports.go`, `reportes.go`, `README.md`, `.github/workflows/ci.yml`, `CHANGELOG.md`
- `adapters/http/identidad/identidad.go`
- `internal/alcance/regla.go`, `internal/alcance/proyeccion.go`, `internal/alcance/consumidor.go`, `internal/alcance/reconstructor.go`, `internal/alcance/regla_test.go`
- `internal/proyecciones/proyecciones.go`, `internal/proyecciones/proyecciones_integration_test.go`
- `migrations/reportes/0004_alcance_sujeto.sql`, `migrations/grants_integration_test.go`
- `alcance_integration_test.go`, `reportes_test.go`, `reportes_integration_test.go`, `workers_test.go`

## 2026-11-04 16:40 — platform-go v0.1.9: un token sin rol ni audiencia se rechaza

**Para quién:** quien llama a `reportes` con un token. Un token verificado que no trae claim `audiencia` ni `rol` ahora recibe 401 `no_autorizado`; antes se tomaba como audiencia Interno, que no se acota por tenant (DEC-129). Los tokens con `audiencia` explícita, con `rol` `cliente` o con cualquiera de los roles internos se comportan igual que antes.

**Cambios:**
- `go.mod`/`go.sum`: `pf-pkg-platform-go` v0.1.8 → v0.1.9 (PR #41 de platform-go). Sin cambio de código.

**Verificación:** `gofmt` limpio, `go vet ./...`, `go build ./...` (incluye `./cmd/...`), `go test ./...` sin BD y con `REPORTES_TEST_DB` (Postgres 16 local), `arch-test` (v0.1.1 del CI y v0.1.9) en verde. Ninguna prueba arma un token sin rol contra el `auth.Verifier` real (las que usan claims sin rol pasan por autenticadores falsos), así que no se tocó ningún fixture.

## 2026-11-03 — filtro «viajes en curso» en `reporteViajes` (E8-T17, DT-10)

**Resumen:** `GET /api/v1/reportes/viajes` y el método en proceso `ReporteViajes` aceptan el parámetro opcional `en_curso`. Con `en_curso=true` devuelven los viajes en estado **no terminal** sin importar cuándo se crearon; `desde` y `hasta` pasan a opcionales y, si se mandan, se intersecan con la fecha de creación. Sin `en_curso` el comportamiento es el de siempre: `desde` y `hasta` obligatorios. Antes, un viaje en curso creado fuera del periodo no podía aparecer en la vista, y «viajes en curso» es la primera vista que Producto quiere en el dashboard.

**Para quién:** el `bff` y el panel interno (E8-T17). La audiencia Cliente sigue recibiendo 403. `reporteEstados` no cambia.

**Estados «en curso»:** los no terminales de `contracts/estados/` (ADR 19), derivados de `EstadoViaje.EsTerminal()` del paquete generado; ningún enum se copia a mano. Es lista positiva: un token desconocido o heredado no cuenta como en curso. Los terminales son `CERRADO`, `CANCELADO`, `RECHAZADO_POR_AI27` y `RECHAZADO_POR_CLIENTE`.

**Validación (400 `validacion`):** sin `en_curso` o con `en_curso=false`, faltar `desde` o `hasta`; un rango invertido (también con `en_curso`); fechas que no son RFC 3339; `en_curso` que no es booleano. La regla vive en `consultas.ReporteViajes`, no en el handler, para que la fachada en proceso de `core` la cumpla igual que HTTP. La autorización va primero: un Cliente recibe 403 aunque su petición sea inválida.

**Cambios:**
- `go.mod`/`go.sum`: `pf-pkg-contracts` `tracer.21` → `tracer.36`. Sin renombres de enum (§8). El salto sí rompió una firma: en el cliente generado `ReporteViajesParams.Desde`/`.Hasta` pasan a `*MarcaTiempo` y se añade `EnCurso *bool`.
- `reportes.go`: `parsearViajes` y `fechaOpcional` (el handler solo parsea) y la validación en `consultas.ReporteViajes`. `parsearPeriodo` queda para `reporteEstados`, que sigue exigiendo el rango.
- `internal/proyecciones/proyecciones.go`: `Lector.Viajes` recibe `desde`, `hasta` como `*time.Time` y `soloEnCurso`; filtro `estado_actual = ANY(...)` solo cuando aplica.
- Pruebas: `reportes_test.go` (los 400, sin Postgres), `reportes_integration_test.go` (con cuatro terminales y un viaje en tránsito creado un mes antes: `en_curso` sin rango, con rango, con solo `desde`, sin `en_curso`, `en_curso=false`, fachada, 400 sin parámetros y 403 al cliente) y `proyecciones_integration_test.go` (las seis llamadas a `Viajes` con la firma nueva). Comprobé que las pruebas detectan un filtro roto: al anular el filtro de estados fallan cuatro.

**Atención:** `pf-svc-core` y el `bff` que llamen `ReporteViajes` con `Desde`/`Hasta` por valor dejan de compilar al subir el pin; deben pasar punteros.

**Verificación:** `gofmt` limpio, `go build/vet ./...`, `go build ./cmd/api`, `go test ./...` con `REPORTES_TEST_DB` contra Postgres local y `arch-test` (v0.1.1) OK.

**Archivos modificados:**
- `go.mod`, `go.sum`, `reportes.go`
- `internal/proyecciones/proyecciones.go`
- `reportes_test.go`, `reportes_integration_test.go`, `internal/proyecciones/proyecciones_integration_test.go`
- `CHANGELOG.md`

## 2026-11-03 15:40 — el cliente no lee reportes: 403 (DEC-022 #9)

**Resumen:** `GET /api/v1/reportes/viajes` y `/estados`, y los métodos en proceso `ReporteViajes`/`ReporteEstados`, rechazan a la audiencia **Cliente** con **403** y código `prohibido`. Antes el cliente recibía un reporte acotado a su empresa; DEC-022 #9 dice que el cliente no accede al dashboard interno. La audiencia **Interno** no cambia: ve a todos los clientes (DEC-129). Sin claims sigue `401 no_autorizado`.

**Para quién:** `bff` y el panel interno no cambian. Un portal de cliente que llamara estas rutas ahora recibe 403 (hoy ninguno las consume).

**Cambios:**
- `reportes.go`: `tenantDe` se sustituye por `autorizarLectura`: solo pasa la audiencia Interno; cualquier otra recibe `platformerrors.NewProhibido`. Se retira la rama que acotaba al tenant del cliente, ya inalcanzable; el lector recibe siempre tenant `nil`. `codigoDe` traduce `CategoryProhibido` a `"prohibido"` (el contrato ya declara 403 `Prohibido` en las dos operaciones).
- `go.mod`/`go.sum`: `pf-pkg-platform-go` `v0.1.0` → `v0.1.8`, la primera con `NewProhibido`. Sin roturas de build.
- Pruebas: `reportes_test.go` (cliente y audiencia vacía → 403 `prohibido`, sin claims → 401, en las dos rutas y la fachada, sin Postgres) y `reportes_integration_test.go` (Interno por HTTP y fachada: 3 viajes de dos clientes, `APROBADO: 2`, `proyeccion_al` global; cliente con datos propios → 403). Se retira la prueba que afirmaba que el cliente veía su tenant.

**Verificación:** `gofmt` limpio, `go build/vet ./...`, `go build ./cmd/api`, `go test ./...` con `REPORTES_TEST_DB` contra una base desechable de Postgres.app 18 (0 saltadas), `arch-test` (v0.1.1) OK.

## 2026-11-03 13:30 — lecturas internas sin acotar por tenant (DEC-129)

**Resumen:** `GET /api/v1/reportes/viajes` y `/estados` dejan de acotar por el tenant de quien pregunta cuando la audiencia es **Interno**: ven a todos los clientes. Antes un usuario interno real, que lleva el tenant de AI27, recibía un reporte vacío porque los hechos se guardan bajo el tenant del cliente (DEC-112). La audiencia Cliente (y cualquier audiencia que no sea Interno) sigue acotada a su tenant (DEC-129 #2, P9).

**Para quién:** el dashboard interno (E6-T2, DEC-022 #9) y quien lo consuma por `bff`.

**Cambios:**
- `reportes.go`: `tenantDe` devuelve `*string`; `nil` para Interno (sin filtro), el tenant del token para el resto. Sin claims, o sin tenant fuera de Interno, sigue `no_autorizado`.
- `internal/proyecciones/proyecciones.go`: `Viajes`, `Estados` y la frescura reciben `tenantID *string`; `nil` lee todos los tenants. La frescura (`proyeccion_al`/`stale`) usa el mismo filtro que las filas, así que para Interno es la global.
- Pruebas: `reportes_test.go` (alcance por audiencia) y casos nuevos en `proyecciones_integration_test.go` (dos tenants: Interno ve los 4 viajes y `APROBADO: 2`, cliente B ve solo los suyos, frescura global `t2` sin `stale` donde la de A sola sí lo es).

**Verificación:** `gofmt` limpio, `go build/vet ./...`, `go test ./...` con `REPORTES_TEST_DB` contra una base desechable de Postgres.app 18 (0 saltadas), `arch-test` (v0.1.1) OK.

## 2026-10-28 — tracer.21: subir el pin de contrato

**Resumen:** se sube el pin de `pf-pkg-contracts` de `v0.1.0-tracer.10` a `v0.1.0-tracer.21` (+11 olas). `reportes` solo usa los tipos de sus dos reportes de viaje (`reporteViajes`/`reporteEstados`), que no cambiaron en ese rango; el salto es aditivo. Solo `go.mod`/`go.sum`.

**Para quién:** alineación de versión de contrato con el resto del backend. No habilita superficie nueva de reportes (sigue bloqueada por contrato/historias, R6/R8/R9/R12).

**Cambios:**
- `go.mod`/`go.sum`: `api-client-go` `v0.1.0-tracer.10` → `v0.1.0-tracer.21`.

**Verificación:** `go build/vet ./...`, `go test ./...` (6 paquetes ok), `gofmt` limpio, `arch-test` (v0.1.1) PASS. Sin renombres de enum (§8), pese al salto de 11 olas.

## 2026:10:19 — fijar el pin de contrato al tag tracer.10 (E6-T2)

**Resumen:** Se sube el pin de `pf-pkg-contracts` de la pseudo-versión al commit de `tracer.10` (PR #38, antes sin tag) al **tag publicado `v0.1.0-tracer.10`**. Cierra el `shortcut` que dejó el commit anterior: la regla git-workflow §7 exige que reportes no promueva a `-m` apuntando a un commit de rama `-d`, y el tag ya existe. `tracer.11` no toca `reportes`, por eso el pin se queda en `tracer.10`.

**Cambios:**
- `go.mod`: pin a `v0.1.0-tracer.10`; se retira el comentario de `shortcut`.
- `go.sum`: `go mod tidy`.

**Verificado:** `go build`/`vet` en verde; `gofmt` limpio; `arch-test OK`; suite completa (unit + integración con Postgres local) en verde.

## 2026:10:17 00:40 — lecturas HTTP con marca de frescura (E6-T2)

**Resumen:** Se montan las dos lecturas de reportes, `GET /api/v1/reportes/viajes` y `GET /api/v1/reportes/estados`, sobre las proyecciones ya pobladas (E6-T1). Cada respuesta declara su marca de frescura (`proyeccion_al` + `stale`), que era la brecha R3 que las bloqueaba. El contrato la añadió en tracer.10.

**Contexto:** `reportes` es una proyección por eventos (ADR 18): puede ir atrasada, así que la respuesta debe declarar hasta qué momento aplicó eventos (`reportes.md` (i)). El techo de frescura que decide `stale` es configuración del servicio (`REPORTES_TECHO_FRESCURA`, default 60s en standalone), no del contrato.

**Pin de contrato (shortcut):** `pf-pkg-contracts` queda pineado por **pseudo-versión** al commit de tracer.10 en `pf-contracts-d` (PR #38, aún sin tag). Subir a `v0.1.0-tracer.10` en cuanto el tag se publique, y ANTES de que reportes promueva a `-m` (git-workflow §7).

**Cambios:**
- `internal/proyecciones/proyecciones.go`: `Lector` con `Viajes` y `Estados` sobre el pool `svc_reportes`, filtrando por tenant antes de agregar (P9); `frescura()` deriva `proyeccion_al` de `MAX(hecho_viaje.aplicado_hasta)` y `stale` contra el techo configurable.
- `reportes.go`: `Routes` monta las dos rutas delegando en `Consultas()` (I3); `ConsultasAPI` implementada (ya no devuelve "no implementado"); `tenantDe` saca el tenant del sujeto autenticado (DEC-495); helpers `escribirJSON`/`escribirError`/`codigoDe` portados del patrón de catalogos; `Deps.TechoFrescura` nuevo.
- `cmd/api/main.go`: cablea `TechoFrescura` desde `REPORTES_TECHO_FRESCURA`.
- `errores.go`: eliminado (su único símbolo `errNoImplementado` quedó sin uso).
- Pruebas de integración del `Lector` contra Postgres real: lecturas, aislamiento de tenant, frescura no-stale, stale y tenant sin datos.

**Verificado:** `go build`/`vet` en verde; `gofmt` limpio; `arch-test OK` (única arista saliente: identidad); la suite de integración (`TestLector` + el preexistente `TestProyeccion`) pasa contra Postgres 16 efímero.

**Archivos modificados:**
- `reportes.go`, `cmd/api/main.go`, `go.mod`, `go.sum`
- `internal/proyecciones/proyecciones.go`, `internal/proyecciones/proyecciones_integration_test.go`, `internal/proyecciones/export_test.go`
- `errores.go` (eliminado)
- `CHANGELOG.md`

## 2026:10:14 (hora local) — alinear la promoción al estándar de los backends

**Resumen:** reportes adopta el mismo par de workflows de promoción que ya usan los otros repos de backend (`pf-svc-catalogos`, `pf-svc-operacion`, `pf-svc-identidad`, `pf-svc-bff`, `pf-svc-core`, `pf-pkg-platform-go`): `promotion-pr-dq.yml` y `promotion-pr-qm.yml`, ambos con **merge manual**. Reemplaza la propuesta previa de auto-merge en `q→m` (PR #13, `automerge-promotion.yml`), que divergía del estándar: el último salto a producción se decide y se clickea a mano, como en el resto.

**Cambios:**
- `.github/workflows/promotion-pr-dq.yml` (nuevo): mantiene abierto y al día el PR `pf-rep-d → pf-rep-q`. No fusiona; la promoción `d→q` es manual.
- `.github/workflows/promotion-pr-qm.yml` (nuevo): mantiene abierto y al día el PR `pf-rep-q → pf-rep-m`. No fusiona; la promoción a producción es manual.
- Ambos archivos son byte-idénticos a los de los demás backends (derivan la rama destino del sufijo, sin prefijos hardcodeados). `ci.yml` (build/vet/test/arch-test) no cambia: ya estaba alineado.

**Nota:** este cambio supone descartar el PR #13 (auto-merge `q→m`) sin fusionarlo; se cierra en favor del par estándar.

**Verificado:** los dos workflows `diff`-idénticos a los de `pf-svc-catalogos`. YAML válido (mismo contenido ya en producción en 6 repos). No toca código Go.

**Archivos modificados:**
- `.github/workflows/promotion-pr-dq.yml`, `.github/workflows/promotion-pr-qm.yml`
- `CHANGELOG.md`

## 2026:10:14 (hora local)

**Resumen:** E6-T1, lado escritura de la proyección de reportes (plan `.scratch/reportes-proyeccion-e6-t1`). reportes pasa a ser el primer consumidor durable real del sistema: se suscribe al bus, consume los 4 eventos `viaje.*` que `operacion` publica hoy y puebla `hecho_viaje`/`hecho_transicion`, con idempotencia por `inbox_evento`. Habilita las pruebas 4 y 8 del gate G2 (quedan para un slice posterior). Pasos 1 y 2 del plan; el paso 3 (core inyecta el Subscriber) va en PR aparte en `pf-svc-core`.

**Cambios:**
- `internal/proyeccionpg/`: adaptador Postgres de los puertos `Proyeccion`/`Inbox`/`DLQ` del consumidor, contra el pool de `svc_reportes`. `Aplicar` abre una tx, proyecta por tipo y registra el `evento_id` en `inbox_evento` en la MISMA tx (atomicidad vía `inbox.Registrar`, idempotencia por la PK); `Marcar` queda no-op. Decodificador `bus.Sobre -> consumidores.Evento` (payload JSON crudo). Mapeo por tipo: `viaje.creado` INSERT (`tenant_id = cliente_id`, DEC-495/DEC-049), `viaje.estado_cambiado` UPDATE estado + INSERT transición (tenant leído de `hecho_viaje`), `viaje.asignado`/`.reasignado` UPDATE `unidades_ids`. El borde "transición/asignación sin creado previo" devuelve `ErrTenantDesconocido` para que el bus lo cuarentene en vez de ponchar tenant (ADR 29). La DLQ del consumidor registra metadatos sanitizados en log (ADR 29 §4); la cuarentena de transporte la lleva el bus.
- `migrations/reportes/0003_hecho_viaje_unidades.sql`: agrega `hecho_viaje.unidades_ids UUID[]` para proyectar la escolta tal como llega (ADR 31 / DEC-044; los campos viejos `unidad_id`/`custodios_ids` quedaron `reserved` en el proto). Sin grant nuevo: una columna hereda los privilegios de su tabla. `unidad_id`/`custodios_ids` quedan como columnas muertas (deuda nombrada, su retiro es un refactor aparte).
- `reportes.go`: `Deps.Subscriber bus.Subscriber`; `New()` construye el consumidor durable y lo suscribe a la superficie amplia con los 4 tipos `viaje.*` con productor cuando hay Subscriber; `Workers()` lo devuelve (antes devolvía nil). El handler acusa (nil) un `ErrEventoVenenoso` ya cuarentenado por el consumidor y propaga el resto para que el bus reintente/cuarentene.
- `internal/dbtest/dbtest.go`: `Serializar` (pg_advisory_lock) para que las pruebas de integración de distintos paquetes no se pisen la base. `grants_integration_test.go` y la prueba nueva lo toman.

**Fuera de alcance (nombrado):** `hecho_condicion` y `cerrado_en` (sin productor aún: `viaje.cerrado`/`condicion.*` son E1-T5..T9); lectura HTTP (R3); paso 3 (core) y paso 4 (gate G2).

**Verificado:** gofmt limpio, `go vet ./...`, `go build ./...`, `go build ./cmd/api` (I5), arch-test@v0.1.1 OK. `go test ./...` con `REPORTES_TEST_DB` apuntando a un Postgres local: la prueba de integración del adaptador (4 eventos pueblan su fila, duplicado no duplica, dos tenants no se mezclan, borde sin creado va a `ErrTenantDesconocido`), `TestGrants` con la 0003, y la de `Workers()`. Suite estable en paralelo tras `Serializar` (3 corridas con `-count=1`). Sin DB, las de integración se saltan.

**Archivos modificados:**
- `reportes.go`
- `migrations/reportes/0003_hecho_viaje_unidades.sql`
- `internal/proyeccionpg/{decodificador.go,adaptador.go,adaptador_integration_test.go}`
- `internal/dbtest/dbtest.go`, `migrations/grants_integration_test.go`
- `workers_test.go`

## 2026:10:07 16:25

**Resumen:** Se exporta `PresupuestoRevocacion` para la arista restringida a `identidad` (RevocacionPort), por la obligación I3. Brecha detectada al cablear el prompt 09: el adaptador EN PROCESO de `pf-svc-core` para la revocación no tenía de dónde leer el presupuesto, porque el consumidor no lo exportaba.

**Cambios:**
- `ports.go`: se agrega `PresupuestoRevocacion` (`2 * time.Second`) exportado, junto al puerto `RevocacionPort`. `core` lo lee de aquí para el adaptador en proceso, en vez de duplicar el número (I3, ADR 17). El comentario distingue este presupuesto (una llamada puntual) del umbral de frescura del canal (15 s / 30 s, ADR 26).

**Verificado:** gofmt limpio, `go vet ./...`, `go build ./...`, `go test ./...`, build `-mod=readonly`, arch-test@v0.1.1 OK.

**Archivos modificados:**
- `ports.go`

## 2026:10:05 (hora local)

**Resumen:** Scaffold inicial del módulo `reportes` (prompt 06): superficie pública, esquema de proyección alimentado por eventos, puerta única de presupuesto, consumidores idempotentes, arranque standalone y CI. Contrato-primero contra `pf-pkg-contracts v0.1.0-tracer.3`; lo que falta en el contrato se deja sin montar y se reporta.

**Cambios:**
- `go.mod`: `module github.com/AI27-Tech/pf-svc-reportes`; fija `pf-pkg-contracts v0.1.0-tracer.3`, `pf-pkg-platform-go v0.1.0`, `pgx/v5`. Sin requerir ningún `pf-svc-*`.
- `reportes.go`: superficie pública `New`/`Routes`/`Workers`/`Consultas`. `Consultas()` tipada con los tipos generados de `reportes`; `ReporteViajes`/`ReporteEstados` existen (R2) pero devuelven "no implementado" y no se montan rutas por falta de la marca de frescura (R3).
- `ports.go`: `CatalogosPort` (lectura a una fecha; lote bloqueado por R11) con `PresupuestoCatalogos` exportado para paridad I3; `RevocacionPort` restringido (DEC-051).
- `migrations/reportes/0001_init.sql`: esquema `reportes`, rol `svc_reportes` con `USAGE` solo sobre él (ningún GRANT ajeno, ADR 18), `inbox_evento`, `hecho_viaje`, `hecho_transicion`, `hecho_condicion` (solo `INCIDENCIA`).
- `adapters/http/catalogos/`: adaptador HTTP de `CatalogosPort` con el cliente generado y la taxonomía de la plataforma.
- `internal/presupuesto/`: puerta única (tiempo/cancelación, con prueba de timeout → Degradado). `internal/consumidores/`: dedup por `evento_id` + proyección en una unidad atómica, DLQ para evento venenoso, punto de extensión de reconstrucción (R12); con pruebas de no-duplicación y de cuarentena. `internal/revocacion/`: proyección de tombstones detrás de un puerto de difusión. `internal/proyecciones/`: forma de resultado con frescura. `doc.go` con TODO en `entrega` (R9), `dimcatalogo` (R8/R11), `exportacion` (R6) y `reconciliador` (R12).
- `cmd/api/main.go`: arranque standalone (I5) con el pool de `svc_reportes` y el adaptador HTTP de catalogos. `tools.go`, `.github/workflows/ci.yml`, `.gitignore`, `README.md` (con la tabla de brechas R3–R12).

**Verificado:** gofmt limpio, `go vet ./...`, `go build ./...`, `go test ./...`, build de `cmd/api` (I5), build `-mod=readonly`, arch-test OK (solo importa las aristas declaradas a catalogos e identidad).

**Brechas reportadas (no inventadas):** R3 (frescura, bloquea rutas), R4/R5/R6 (cumplimiento/flota/exportaciones), R8 (`catalogo.actualizado` sin versión), R9 (entrega de mensajeria), R11 (lectura por lote), R12 (reconstrucción). En espera de ADR 32: adaptador real del broker y manifiestos de despliegue.

**Archivos modificados:**
- `go.mod`, `go.sum`, `.gitignore`
- `reportes.go`, `ports.go`, `errores.go`, `tools.go`
- `migrations/migrations.go`, `migrations/reportes/0001_init.sql`
- `adapters/http/catalogos/catalogos.go`
- `internal/{presupuesto,consumidores,revocacion,proyecciones,entrega,dimcatalogo,exportacion,reconciliador}/`
- `cmd/api/main.go`
- `.github/workflows/ci.yml`, `README.md`

## 2026:10:06 12:55

**Resumen:** Se agregó la plantilla de Pull Request del backend, adaptada al stack Go de AI27.

**Cambios:**
- Se agregó `.github/pull_request_template.md` con secciones de invariantes de arquitectura (I1-I5, contrato primero), base de datos, eventos/bus, verificación (go build/vet/test, arch-test, gofmt), CHANGELOG y checklist de convenciones.

**Archivos modificados:**
- `.github/pull_request_template.md`

## 2026:10:06 12:48

**Resumen:** Se agregó la regla de steering de CHANGELOG y este archivo, antes de que el repo tenga código, para que la convención esté vigente desde el inicio.

**Cambios:**
- Se agregó `.kiro/steering/changelog.md` (`inclusion: always`): toda modificación del repo debe registrarse aquí, en español, con marca de tiempo, resumen, cambios y archivos modificados.
- Se creó `CHANGELOG.md`.

**Archivos modificados:**
- `.kiro/steering/changelog.md`
- `CHANGELOG.md`
