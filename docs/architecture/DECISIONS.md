# Decisiones de arquitectura

Registro de las decisiones técnicas del proyecto y de su razón de ser. El
detalle de las capas y sus reglas vive en [`ARCHITECTURE.md`](./ARCHITECTURE.md).

**Cómo usar este archivo**

- Las decisiones nuevas se agregan al final, con el siguiente número.
- Una decisión que deja de aplicar no se borra: se marca como
  **Reemplazada por DEC-XXX**, para conservar el porqué.
- Una decisión **Aceptada** todavía no está en el código. Al implementarla pasa
  a **Implementada**.
- Los temas que aún no se deciden viven en [Pendientes](#pendientes), sin
  número. Al decidirse, pasan a ser una DEC.

**Contexto del proyecto**

- Hoy solo existe el backend.
- El cliente principal será una aplicación de escritorio en Flutter. También
  habrá una landing page. Ninguna de las dos se ha empezado.
- Después de quotes siguen contratos, plataformas de pago y tasks.

## Índice

| # | Decisión | Estado | Fecha |
|---|----------|--------|-------|
| [DEC-001](#dec-001--capas-con-dependencias-hacia-domain) | Capas con dependencias hacia `domain` | Implementada | 2026-08-31 |
| [DEC-002](#dec-002--monorepo-con-varios-servicios-y-shared) | Monorepo con varios servicios y `shared` | Implementada | 2026-09-07 |
| [DEC-003](#dec-003--sqlc-con-el-código-generado-en-el-repo) | sqlc con el código generado en el repo | Implementada | 2026-09-22 |
| [DEC-004](#dec-004--montos-y-cantidades-viajan-como-string-en-json) | Montos y cantidades viajan como string en JSON | Implementada | 2026-10-12 |
| [DEC-005](#dec-005--dto-dominio-y-filas-de-sqlc-son-tipos-separados) | DTO, dominio y filas de sqlc son tipos separados | Implementada | 2026-11-30 |
| [DEC-006](#dec-006--money-y-currency-en-sharedmoney) | Money y Currency en `shared/money` | Implementada | 2026-11-30 |
| [DEC-007](#dec-007--el-dinero-se-guarda-en-centavos-enteros) | El dinero se guarda en centavos enteros | Implementada | 2026-11-30 |
| [DEC-008](#dec-008--solo-mxn-y-usd) | Solo MXN y USD | Implementada | 2026-11-30 |
| [DEC-009](#dec-009--overrides-de-sqlc-para-montos-y-monedas) | Overrides de sqlc para montos y monedas | Implementada | 2026-11-30 |
| [DEC-010](#dec-010--errores-con-kind-y-code) | Errores con `Kind` y `Code` | Implementada | 2026-11-30 |
| [DEC-011](#dec-011--linter-estricto-con-versión-fija) | Linter estricto con versión fija | Implementada | 2026-12-02 |
| [DEC-012](#dec-012--el-ci-es-la-puerta-de-entrada-a-main) | El CI es la puerta de entrada a `main` | Implementada | 2026-12-02 |
| [DEC-013](#dec-013--migraciones-con-goose-y-down-probado) | Migraciones con goose y `Down` probado | Implementada | 2026-09-01 |
| [DEC-014](#dec-014--ids-uuidv7-y-código-legible) | IDs UUIDv7 y código legible | Implementada | 2026-09-15 |
| [DEC-015](#dec-015--formato-único-de-respuesta-http) | Formato único de respuesta HTTP | Implementada | 2026-08-31 |
| [DEC-016](#dec-016--la-configuración-solo-se-lee-en-configgo) | La configuración solo se lee en `config.go` | Implementada | 2026-08-27 |
| [DEC-017](#dec-017--la-versión-de-go-vive-en-gomod) | La versión de Go vive en `go.mod` | Implementada | 2026-12-02 |
| [DEC-018](#dec-018--stack-base) | Stack base | Implementada | 2026-08-27 |
| [DEC-019](#dec-019--pdf-de-quotes-con-gpdf-detrás-de-docsmod) | PDF de quotes con gpdf detrás de `docsmod` | Implementada | 2026-11-26 |
| [DEC-020](#dec-020--correo-transaccional-con-resend) | Correo transaccional con Resend | Implementada | 2026-12-11 |
| [DEC-021](#dec-021--templates-de-correo-en-el-dashboard-de-resend) | Templates de correo en el dashboard de Resend | Implementada | 2026-12-11 |

---

## DEC-001 — Capas con dependencias hacia `domain`

**Estado:** Implementada (2026-08-31)

**Decisión:** `handler`, `service` y `repository` dependen de interfaces de
`domain`, nunca de structs concretos de otra capa. Solo `server.go` conoce todas
las implementaciones, porque su trabajo es ensamblarlas.

**Razón:** `domain` es el núcleo; si depende de algo externo, deja de ser el
centro. Las interfaces permiten probar el service con mocks y cambiar una
implementación sin tocar la lógica de negocio.

**Consecuencias:**

- Cada recurso nuevo requiere su interfaz en `domain` y su wiring en
  `server.go`.
- Las reglas se verifican con `depguard` en el linter (DEC-011): un import
  prohibido entre capas no pasa el CI.

---

## DEC-002 — Monorepo con varios servicios y `shared`

**Estado:** Implementada (2026-09-07)

**Decisión:** cada servicio vive en `services/`, con su propio `internal/`. El
código común vive en `shared/`, bajo un solo `go.mod`.

**Razón:** poder crecer a varios servicios. Go impide importar el `internal/` de
otro servicio, así que lo común necesita un lugar propio.

**Consecuencias:** a `shared` solo entra lo que significa lo mismo en todos los
servicios. `shared` nunca importa de `services`. Las reglas de negocio se quedan
en el `domain` de su servicio.

---

## DEC-003 — sqlc con el código generado en el repo

**Estado:** Implementada (2026-09-22)

**Decisión:** las queries se escriben en SQL y sqlc genera el código Go en
`repository/sqlgen`, que se incluye en el repo.

**Razón:** reemplaza el SQL y los `Scan` escritos a mano en los repositorios. El
código generado se versiona para que compilar no requiera tener sqlc instalado.

**Consecuencias:**

- `sqlgen` no se edita a mano: se cambian las queries, las migraciones o
  `sqlc.yaml` y se ejecuta `sqlc generate`.
- Todo `DELETE` usa `:execrows`, para poder responder 404 cuando no borró nada.
  Lo exige una regla en `sqlc.yaml`.
- El CI verifica con `sqlc diff` que `sqlgen` esté al día con las queries y
  migraciones, y con `sqlc vet` las reglas de `sqlc.yaml`.

---

## DEC-004 — Montos y cantidades viajan como string en JSON

**Estado:** Implementada (2026-10-12)

**Decisión:** `quantity`, `unit_price`, `subtotal` y `total` se envían y reciben
como string (`"10.50"`). Los DTO solo usan tipos básicos, sin exponer tipos del
dominio ni de librerías.

**Razón:** el cliente recibe el valor exacto, sin depender de cómo interpreta
los números cada parser de JSON.

**Consecuencias:** el cliente debe enviar `"16"`, no `16`. El DTO los convierte
en `ToDomain()`.

---

## DEC-005 — DTO, dominio y filas de sqlc son tipos separados

**Estado:** Implementada (confirmada el 2026-11-30, al revisar el flujo de quotes)

**Decisión:** se conservan las conversiones DTO ↔ dominio y dominio ↔ sqlgen.
Los structs de sqlc no se usan como dominio.

**Razón:** cada tipo cambia por un motivo distinto: el DTO con la API, el dominio
con el negocio y la fila con la base de datos. Además, una quote necesita items
y reglas de estado que una fila no tiene.

**Alternativa descartada:** usar los structs de sqlc en todas las capas. Es menos
código, pero cada migración cambiaría las reglas de negocio y la API.

**Consecuencias:**

- Hay mapeo manual de campos. Un campo olvidado compilaba y se perdía en
  silencio, como pasó con `project_resume` y `functionality_example`.
- Desde DEC-011, `exhaustruct_v5` obliga a asignar todos los campos al construir
  structs de `domain`, `sqlgen` y `dto` en esas capas. Un campo olvidado ya no
  pasa el linter.

---

## DEC-006 — Money y Currency en `shared/money`

**Estado:** Implementada (2026-11-30)

**Decisión:** `Amount` y `Currency` viven juntos en `shared/money`, fuera de
`domain`.

**Razón:**

- Son reglas genéricas que también usarán contratos y pagos.
- Dentro de `domain`, cualquier archivo podía construir un monto sin validarlo.
  Desde otro paquete solo se crea con sus constructores.
- Van en un solo paquete porque la moneda define cuántos decimales tiene el
  monto: cambian juntos.

**Alternativas descartadas:** `internal/domain/money`, porque otro servicio no
podría importarlo; `crm-pm-service/pkg`, porque pagos dependería del CRM.

**Consecuencias:** `money` tiene errores propios y no conoce los de ningún
servicio. Quien lo usa los traduce a sus errores de `domain`.

---

## DEC-007 — El dinero se guarda en centavos enteros

**Estado:** Implementada (2026-11-30). Reemplaza el `Money` basado en `decimal`.

**Decisión:** `Amount` guarda un `int64` en centavos, igual que el `BIGINT` de la
base de datos. No incluye la moneda.

**Razón:** con `decimal` se comprobaron estos problemas:

- El total no coincidía con la suma de las líneas (3.32 + 3.32 daba 6.63).
- Un precio enorme se guardaba como otro valor por overflow.
- Un precio como `1e100000000` ocupaba la CPU por más de 25 segundos.

**Consecuencias:**

- `Mul` redondea cada línea a centavos, con el mismo criterio que Postgres. El
  total siempre es la suma de las líneas.
- `Add` y `Mul` devuelven error si hay overflow.
- `ParseAmount` acepta hasta 2 decimales y un máximo de 999,999,999.99. El
  máximo no aplica a totales ni a lo leído de la base de datos.
- Los montos negativos son válidos, para futuros reembolsos. Exigir un precio
  mayor a cero es regla de cada dominio.
- Evitar sumar monedas distintas es responsabilidad de quien contiene el monto.
  Una quote tiene una sola moneda.
- NULL es error, no $0.00. Las columnas nullable usan `*Amount`.

---

## DEC-008 — Solo MXN y USD

**Estado:** Implementada (2026-11-30)

**Decisión:** `Currency` acepta una lista cerrada: MXN y USD.

**Razón:** `Amount` asume 2 decimales, y no todas las monedas los tienen: JPY usa
0 y KWD usa 3. La validación anterior aceptaba cualquier código ISO, incluidos
`XXX` (sin moneda) y `XTS` (pruebas).

**Consecuencias:**

- Agregar otra moneda de 2 decimales es agregarla a la lista. Una con otra
  cantidad de decimales requiere cambiar el parseo y el formato de `Amount`.
- Un registro con una moneda fuera de la lista no se puede leer.

---

## DEC-009 — Overrides de sqlc para montos y monedas

**Estado:** Implementada (2026-11-30)

**Decisión:** en `sqlc.yaml`, las columnas de montos y monedas se generan como
`money.Amount` y `money.Currency`.

**Razón:** elimina las conversiones manuales en el repository. La conversión vive
una sola vez, en `Value` y `Scan`.

**Consecuencias:** cada columna nueva de monto o moneda necesita su override.

---

## DEC-010 — Errores con `Kind` y `Code`

**Estado:** Implementada (2026-11-30)

**Decisión:** un error de `domain` tiene dos datos:

- **`Kind`:** qué tipo de problema es (`Invalid`, `NotFound`, `Conflict`,
  `Timeout`, `Internal`). Son pocos y fijos.
- **`Code`:** qué pasó exactamente (`quote_not_draft`). Es único por error.

Los errores del servicio se definen en dos archivos:

| Archivo | Responsabilidad |
|---------|-----------------|
| `domain/errors.go` | Qué puede fallar en el negocio |
| `handler/errors.go` | Cómo se le responde al usuario |

**Razón:**

- El usuario debe recibir una respuesta genérica, y el log todo el contexto.
  Antes, el mismo texto servía para ambos y exponía detalles internos.
- Antes, cada error se mapeaba a mano y uno olvidado terminaba en 500: de 25
  errores, solo 5 estaban mapeados. Con `Kind`, un error nuevo ya tiene su
  status.
- `domain` se usa fuera de HTTP, así que no debe conocer sus códigos. `Kind`
  describe el problema y cada entrada (HTTP, gRPC, jobs) lo traduce.
- El `Code` permite que el cliente sepa qué corregir sin leer el mensaje.

**Qué ve cada quien:**

| Dato | Sale de | Usuario | Log |
|------|---------|---------|-----|
| Status HTTP | `Kind` | Sí | — |
| Mensaje genérico | `Kind` | Sí | — |
| Código | `Code` | Sí | Sí |
| Cadena completa y causa | `err` | **No** | Sí |

**Consecuencias:**

- El handler nunca envía `err.Error()` al usuario.
- El repository traduce los errores de Postgres a errores de `domain` y conserva
  el original con `fmt.Errorf("%w: %w", ...)`, sin definir errores propios.
- Un error que no es de `domain`, o uno de `Kind` `Internal`, se responde como
  `internal_error`, sin detalles ni su `Code` real.
- Si el cliente cerró la conexión, se responde 499 sin body y se registra como
  `Info`, no como error.
- `error.code` deja de repetir el status (`bad_request`, `conflict`). Aún no hay
  clientes que dependan de esos valores.

**Alternativa descartada:** un mensaje por cada `Code`. Basta uno genérico por
`Kind`; si el cliente necesita más detalle, lo decide con el `code`.

---

## DEC-011 — Linter estricto con versión fija

**Estado:** Implementada (2026-12-02)

**Decisión:** golangci-lint v2 con un conjunto estricto de linters, configurado
en `.golangci.yml`. La versión es la misma en local (`make lint`) y en el CI.

**Razón:** el proyecto será la base de varios servicios. Las reglas que dependen
de la memoria se rompen; las que verifica una herramienta, no. Los linters
principales cubren problemas que ya ocurrieron o que la arquitectura prohíbe:

| Linter | Qué evita |
|--------|-----------|
| `depguard` | Imports entre capas que violan DEC-001, y `shared` importando de `services` |
| `exhaustruct_v5` | Campos olvidados al mapear entre capas (DEC-005) |
| `wrapcheck` | Errores sin contexto al cruzar capas |
| `forbidigo` | `fmt.Print*` en vez del logger, `gin.H` en vez de DTOs, `viper.Get*` fuera de `config.go` |
| `tagliatelle` | JSON que no sea `snake_case` |
| `govet` (todos) | Bugs del lenguaje, como variables que ocultan a otras (`shadow`) |

**Consecuencias:**

- Un `//nolint` debe nombrar el linter y explicar por qué
  (`//nolint:unparam // driver.Valuer exige devolver error`). Lo exige
  `nolintlint`.
- La versión está fija: una versión nueva puede traer reglas nuevas y romper el
  CI sin cambios en el código. Se actualiza a propósito, en local y en el CI a
  la vez.
- `make lint` guarda un reporte con fecha en `lint-reports/`, que no se sube al
  repo.
- Si un paquete cambia de carpeta, las rutas de `depguard` y de las exclusiones
  deben actualizarse.

---

## DEC-012 — El CI es la puerta de entrada a `main`

**Estado:** Implementada (2026-12-02)

**Decisión:** todo cambio entra a `main` por PR, y el PR debe pasar estos jobs:

| Job | Qué verifica |
|-----|--------------|
| Build & Test | `go.mod` ordenado y sin alteraciones, formato, compilación y tests con `-race` |
| Lint | DEC-011 |
| sqlc | DEC-003 |
| Migrations | DEC-013 |
| Vulnerabilities | `govulncheck`: vulnerabilidades conocidas que el código sí alcanza |

**Razón:** el negocio manejará cotizaciones, contratos y pagos. Un error que
llega a `main` llega a producción.

**Consecuencias:**

- Las actions se fijan por SHA de commit, no por etiqueta: una etiqueta se puede
  mover a código malicioso; un SHA no. Dependabot las actualiza una vez por
  semana, junto con las dependencias de Go.
- El CI corre también cada lunes, para detectar vulnerabilidades nuevas aunque
  no haya commits.
- En un PR, un push nuevo cancela la ejecución anterior. En `main`, nunca: cada
  commit de `main` queda verificado.
- El token del workflow solo puede leer. Un job que necesite más permisos los
  pide para sí mismo.
- Para que el CI bloquee y no solo informe, `main` necesita una regla de
  protección que exija estos jobs.
- `govulncheck` solo reporta lo que el código alcanza. Una dependencia nueva
  puede volver alcanzable una vulnerabilidad que ya existía: al agregar Resend,
  `golang.org/x/net` (que llegaba por Gin) empezó a fallar el job.

---

## DEC-013 — Migraciones con goose y `Down` probado

**Estado:** Implementada (2026-09-01). La prueba de `Down` en CI, desde el
2026-12-02.

**Decisión:** el esquema se maneja con migraciones SQL de goose. Toda migración
tiene su sección `Down`.

**Razón:** el esquema cambia con el código y debe poder reconstruirse desde cero
en cualquier ambiente. El `Down` permite revertir un despliegue.

**Consecuencias:**

- El CI aplica todas las migraciones, las revierte hasta 0 y las vuelve a
  aplicar, contra Postgres real (16; ver Pendientes sobre la versión). Un `Down` roto se descubre en el PR, no
  durante un rollback en producción.
- Las migraciones también son el esquema que lee sqlc (DEC-003).
- Una migración ya aplicada en un ambiente compartido no se edita: se crea una
  nueva.

---

## DEC-014 — IDs UUIDv7 y código legible

**Estado:** Implementada (2026-09-15)

**Decisión:** cada entidad usa un UUIDv7 como ID, generado en `shared/idgen`.
Las que el usuario ve tienen además un código legible:
`<PREFIJO>-<año>-<8 hex>` (`Q-2026-a4f01c9e`).

**Razón:**

- UUIDv7 empieza con el timestamp, así que los IDs nuevos quedan ordenados y el
  índice de Postgres no se fragmenta como con UUIDv4.
- Generar el ID en la aplicación permite conocerlo antes del `INSERT`.
- El usuario no puede dictar un UUID por teléfono; un código corto, sí.

**Consecuencias:**

- El código usa los bytes aleatorios del UUID, no los del timestamp, para que
  dos entidades creadas en el mismo milisegundo no compartan código.
- Son 32 bits aleatorios: las colisiones son raras pero posibles. Crear una
  entidad debe reintentar con otro código si choca (ver Pendientes).

---

## DEC-015 — Formato único de respuesta HTTP

**Estado:** Implementada (2026-08-31)

**Decisión:** toda respuesta JSON tiene la forma `{"data": ...}` o
`{"error": {"code": ..., "message": ...}}`, definida en `shared/contracts` y
escrita con `shared/response`. Los campos van en `snake_case`.

**Razón:** el cliente procesa todas las respuestas igual, sin casos especiales
por endpoint. Al vivir en `shared`, todos los servicios responden igual.

**Consecuencias:**

- Los handlers responden con `response.*` y DTOs, nunca con `gin.H`. Lo
  verifica `forbidigo`.
- `snake_case` lo verifica `tagliatelle`.
- `204 No Content` no lleva body, como indica la especificación HTTP.

---

## DEC-016 — La configuración solo se lee en `config.go`

**Estado:** Implementada (2026-08-27)

**Decisión:** las variables de entorno se leen una sola vez, en
`cmd/config/config.go`, y se pasan como valores al resto del código.

**Razón:** un `viper.Get` en cualquier archivo esconde de qué depende cada
paquete y hace que los tests dependan del ambiente.

**Consecuencias:** `forbidigo` prohíbe `viper.Get*` fuera de `config.go`. Una
variable nueva se agrega ahí y se pasa por el constructor.

---

## DEC-017 — La versión de Go vive en `go.mod`

**Estado:** Implementada (2026-12-02)

**Decisión:** la línea `go` de `go.mod` es la única fuente de la versión de Go.
Se sigue la última versión estable.

**Razón:** las versiones de parche de Go suelen corregir vulnerabilidades de la
biblioteca estándar. Con una sola fuente, el CI y el desarrollo local no se
desincronizan.

**Consecuencias:**

- El CI la lee con `go-version-file: go.mod`; no se repite en ningún otro lugar.
- Se actualiza con `go get go@<versión>`, no editando el archivo, para que Go
  valide las dependencias.
- golangci-lint debe estar compilado con una versión de Go igual o mayor.
- Una versión de seguridad de Go hace fallar el job de vulnerabilidades en
  cualquier PR, aunque no toque el código afectado (pasó con 1.27.5). Se
  resuelve subiendo la versión, no ignorando el aviso.

---

## DEC-018 — Stack base

**Estado:** Implementada (2026-08-27)

**Decisión:**

| Pieza | Elección |
|-------|----------|
| Lenguaje | Go |
| HTTP | Gin |
| Base de datos | Postgres (17.7 en desarrollo; 16 en tests y CI, ver Pendientes) |
| Driver | pgx/v5 |
| Acceso a datos | sqlc (DEC-003), sin ORM |
| Tests de integración | testcontainers, con Postgres real |
| PDF | gpdf (DEC-019) |
| Correo | Resend (DEC-020) |

**Razón:**

- Sin ORM, el SQL que corre es el que está escrito; sqlc le da seguridad de
  tipos sin ocultarlo.
- Los tests de integración usan Postgres real porque las reglas importantes
  viven en la base de datos: `CHECK`, redondeo y transacciones. Un mock no las
  prueba.

**Consecuencias:** los tests de integración necesitan Docker. Se omiten con
`go test -short`.

---

## DEC-019 — PDF de quotes con gpdf detrás de `docsmod`

**Estado:** Implementada (2026-11-26)

**Decisión:** el PDF de una quote se genera en `infrastructure/projdocs` con
gpdf y la fuente Inter embebida. El service lo usa a través de la interfaz
`docsmod.QuoteRenderer`.

**Razón:**

- gpdf es Go puro: no requiere otro servicio ni binarios externos.
- Con la interfaz, `quoteserv` no conoce la librería. Cambiar de generador solo
  cambia `projdocs` y el wiring en `server.go`.

**Consecuencias:**

- `depguard` prohíbe importar gpdf fuera de `projdocs`.
- `docsmod` conoce a `quotesmod` y `usermod`. Ningún modelo puede importar
  `docsmod`, porque se formaría un ciclo. Lo verifica `depguard`.
- El diseño del PDF está escrito en Go: cualquier cambio visual requiere
  programar y desplegar (ver Pendientes sobre Gotenberg).
- Las fuentes viven en `assets/fonts` y se embeben con `go:embed`.

---

## DEC-020 — Correo transaccional con Resend

**Estado:** Implementada (2026-12-11)

**Decisión:**

| Pieza | Elección |
|-------|----------|
| Proveedor | Resend, región `us-east-1` |
| Dominio de envío | Subdominio `mail.mainhelm.app` |
| Remitente | `Mainhelm <notificaciones@mail.mainhelm.app>`, fijo |
| Respuestas | `Reply-To` con el email del freelancer |
| API key | *Sending access*, limitada al dominio |
| Tracking | Aperturas y clics apagados |

**Razón:**

- Cada freelancer usa su propio proveedor (Gmail, Proton, etc.). Enviar con su
  dirección desde nuestros servidores es suplantación: falla SPF y DKIM. Con
  un dominio propio y `Reply-To`, el cliente le responde al freelancer sin que
  tengamos acceso a su buzón.
- Los destinatarios los eligen los usuarios. Rebotes, quejas o abuso afectan la
  reputación del dominio que envía; el subdominio aísla la mayor parte de ese
  daño del dominio principal.
- `us-east-1` queda cerca de donde se desplegará el backend. Los mercados son
  México y Estados Unidos. La región no afecta la entrega de los correos.
- El tracking de clics reescribe los links, lo que parece phishing, y el de
  aperturas no es confiable porque Apple Mail precarga las imágenes. La señal
  confiable es que el cliente abra el link público de la quote.

**Alternativas descartadas:**

- Enviar desde el buzón del usuario con OAuth (Gmail, Outlook): requiere la
  verificación de Google para `gmail.send` y guardar tokens por usuario. Proton
  no tiene API para esto.
- SMTP con las credenciales del usuario: obligaría a guardar contraseñas.

**Consecuencias:**

- El SDK solo se importa en `mailing/client.go`. El service usa
  `mailmod.QuoteMailer`.
- Cada envío lleva una idempotency key. Resend la recuerda 24 horas; un reenvío
  intencional necesita una key distinta.
- Los errores de Resend se traducen a `ErrMailUnavailable` (`KindInternal`) y el
  timeout del cliente HTTP (10 s) a `ErrTimeout`.
- Cambiar de región obliga a dar de alta el dominio de nuevo, con registros DNS
  nuevos.

---

## DEC-021 — Templates de correo en el dashboard de Resend

**Estado:** Implementada (2026-12-11)

**Decisión:** el HTML, el remitente y el preview text viven en templates del
dashboard de Resend, uno por idioma (`quote-send-es`, `quote-send-en`). El
código envía el alias, las variables, `To`, `Reply-To`, el asunto y el PDF.

**Razón:** diseñar y ajustar en el editor de Resend es más rápido que mantener
plantillas en el repo.

**Consecuencias:**

- **Resend no escapa las variables:** las inserta tal cual en el HTML
  (verificado en el código fuente del correo). El texto que escribe el usuario
  pasa por `html.EscapeString` en `buildQuoteMsg`.
- El asunto se arma en el código: es texto plano y no se escapa. Sobrescribe el
  del template.
- Las variables no tienen fallback: si falta una, Resend rechaza el envío. Es
  preferible una falla visible a un correo roto. Sus nombres están en el
  dashboard y en `quote_mailer.go`: renombrar una exige cambiar ambos.
- El template se edita solo con el editor visual. Alternar entre el editor y el
  HTML borra los cambios del otro modo.
- Limitaciones conocidas: el editor fuerza `lang="en"`, y la versión de texto
  plano que genera Resend puede mostrar los valores escapados (`&amp;`).
- El template no está versionado en el repo.

**Alternativa descartada por ahora:** guardar el HTML en el repo y subirlo por
API con un comando. Da versionado y corrige las limitaciones, pero requiere una
API key con más permisos. Se retoma con los templates de usuario.

---

## Pendientes

Temas sin decidir. Al decidirse, cada uno pasa a ser una DEC con número.

**Documentación**

- **Actualizar [`ARCHITECTURE.md`](./ARCHITECTURE.md).** Describe la estructura
  anterior al refactor: la estructura de carpetas, los diagramas (y sus `.mmd`),
  la tabla de reglas por capa y la guía para agregar un recurso nuevo. Debe
  incluir los puertos `docsmod` y `mailmod` con sus adaptadores. La tabla de
  reglas debe coincidir con las rutas de `depguard` en `.golangci.yml`.

**Quotes**

- Duración máxima de una quote: 180 o 365 días.
- Si se rechazan líneas de $0.00.
- El `CHECK total >= subtotal` impide descuentos y retenciones. Depende de cómo
  se manejen los impuestos.
- Transiciones de estado de una quote, y si crear una quote marca al lead como
  `quoted`. Si se puede cotizar un lead perdido.
- Leer una quote con sus items en una sola transacción, para no devolver datos
  inconsistentes.
- Reintentar con otro código si `quote_number` colisiona (DEC-014), en vez de
  responder 409.
- Flujo de envío: token público (aleatorio, guardado como hash), página
  `/q/:token` para aceptar o rechazar, y `valid_until` calculado al enviar, no
  al crear.
- Idioma de la quote: debe ser el del cliente, no el del perfil del freelancer.
  Define el idioma del PDF y del correo.
- Zona horaria de `valid_until` en el correo, a partir de
  `UserProfile.Timezone`.

**Documentos**

- **Reemplazar gpdf por Gotenberg (candidato principal, en evaluación).**
  Gotenberg genera el PDF a partir de HTML y CSS, así que el diseño deja de
  estar en código Go y abre la puerta a templates personalizados por el
  usuario. Costo: es un servicio aparte (un contenedor con Chromium) que hay que
  desplegar y monitorear, y cada PDF es una llamada de red. Si se decide,
  reemplaza a gpdf en DEC-019; `docsmod.QuoteRenderer` se conserva y solo cambia
  `projdocs`.
- Reemplazar `moneyText` de `projdocs` por `money.Amount.Format`, para que el PDF
  y el correo muestren los montos igual.

**Correo**

- Templates creados por los usuarios. Al llegar, manejar todos los templates por
  API desde el repo (ver DEC-021).
- Logo y mensaje personal del freelancer en el correo. Los templates de Resend
  no tienen condicionales: requiere variantes del template.
- Mostrar el nombre del freelancer en el remitente ("Juan Pérez vía Mainhelm").
- Dominio propio del freelancer, como posible función de pago.
- Webhooks de Resend (entregado, rebotado, queja) para mostrar el estado del
  envío.

**Arquitectura**

- **Comunicación entre servicios:** gRPC, HTTP o eventos. Ya existen
  `services/api-gateway` y el target `generate-proto` en el Makefile, pero no
  hay decisión.
- Reemplazar el logger propio (`shared/logger`) por `slog`, y activar
  `sloglint`.
- **Reglas de `depguard` para `mailing` y `mailmod`.** Hoy no existen, así que
  nada impide que el service importe el SDK de Resend o que un handler importe
  `mailmod`. Faltan, como ya existen para gpdf y `docsmod`: prohibir
  `github.com/resend/resend-go` en `domain` y en `service`, y prohibir
  `mailmod` en `http` y en `repository`.
- **Una sola versión de Postgres:** docker-compose usa 17.7, y los tests y el
  CI usan 16. Deben usar la misma que producción, que aún no está definida.
- Autenticación y `user_id`.
- Tabla de clientes, `payment_terms` e impuestos.
- Si cada servicio tendrá su propio `go.mod` (DEC-002 define uno solo).
