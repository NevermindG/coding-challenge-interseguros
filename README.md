# Coding Challenge – Interseguros

## Objetivo y constraints

- Separar responsabilidades: un servicio especializado en cómputo numérico (QR) y otro en agregación/estadística.

- Entregable simple y evaluable: deploy local con Docker, endpoints claros, tests mínimos, docs.

- No estado: servicios stateless; toda la info viaja en el request.

## Servicios y límites (bounded contexts)
### Go API (Fiber + Gonum)

 - Dominio: descomposición QR de matrices.

- Arquitectura interna (Clean/Hexagonal):

    - domain/: reglas puras (validación rectangular, QR con gonum).

    - transport/http: parseo/validación I/O, rutas /v1.

    - infra/nodeclient: puerto/salida a Node (HTTP) con reintentos + circuit breaker.

    - auth/: JWT simple (desactivable en dev).

    - observability/: /metrics para Prometheus.

    - Docker: build multistage + distroless → menor superficie de ataque y peso.

### Node API (Express)

- Dominio: estadísticas (max, min, suma, avg, count) y chequeo de diagonalidad sobre Q/R.

- Estructura:

    - domain/: lógica pura computeStats.

    - routes.v1: transporte/contratos.

    - auth/: JWT simple.

    - observability/: /metrics (Prometheus).

    - /docs con Swagger UI sirviendo openapi.yaml.

## Comunicación y resiliencia

- HTTP síncrono (simple, suficiente para el reto).

- Go→Node con:

    - Timeouts + reintentos con backoff exponencial.

    - Circuit breaker (aísla fallas y evita cascadas).

    - Degradación controlada: si Node cae, Go devuelve Q/R y marca statsStatus:"degraded".

## Seguridad

- JWT (HS256 “light”) en middleware; desactivable si no hay JWT_SECRET.

- Principios básicos:

    - Validación estricta de entrada (matriz rectangular, números finitos).

    - No exponer trazas internas en errores.

    - Producción real: validar y firmar JWT con librería completa, rotación de secretos, rate limiting en gateway, CORS según cliente.

## Observabilidad

    - Prometheus: /metrics en ambos (métricas por defecto + listas para añadir custom).

    - Logs estructurados (via middleware de Fiber y consola en Node).

    - (Extensible) OpenTelemetry para trazas Go→Node.
##
##
##

## Ejecutar
```bash
docker compose build --no-cache
docker compose up
```
## Para ejecutar test
```bash
# Go
docker run --rm -v "${PWD}\go-api:/app" -w /app golang:1.22-alpine sh -c "go mod tidy && go test ./... -v"

# Node
docker run --rm -v "${PWD}\node-api:/app" -w /app node:20-alpine sh -c "npm install && npm test"
```

## Endpoints
### Factorizacion
```bash
curl --location 'http://localhost:8080/v1/factorizacion' \
--header 'Content-Type: application/json' \
--header 'Authorization: Bearer devtoken123456' \
--data '{
    "matrix": [
      [1, 2],
      [3, 4]
    ]
  }'
```
#### Response
```bash
{
    "Q": [
        [
            -0.316227766016838,
            -0.9486832980505138
        ],
        [
            -0.9486832980505138,
            0.316227766016838
        ]
    ],
    "R": [
        [
            -3.1622776601683795,
            -4.427188724235731
        ],
        [
            0,
            -0.6324555320336751
        ]
    ],
    "statsStatus": "degraded"
}
```
### Estadisticas
```bash
curl --location 'http://localhost:3000/v1/estadisticas' \
--header 'Content-Type: application/json' \
--header 'Authorization: Bearer devtoken123456' \
--data '{
    "Q": [[1,0],[0,1]],
    "R": [[1,2],[0,3]]
  }'
```
#### Response
```bash
{
    "max": 3,
    "min": 0,
    "sum": 8,
    "count": 8,
    "average": 1,
    "diagonal": {
        "Q": true,
        "R": false
    },
    "shape": {
        "Q": [
            2,
            2
        ],
        "R": [
            2,
            2
        ]
    }
}
```

- Métricas: `http://localhost:8080/metrics`, `http://localhost:3000/metrics`
- Docs: `http://localhost:3000/docs` (Node). (Go expone `openapi.yaml` en el repo).

> Nota: La validación de JWT es **simple** (solo formato) para el reto. En producción se usaría librería de JWT.
