# Web Threads Bottleneck Demo (Spring Boot + Docker + k6)

PoC para demonstrar gargalo de **threads do servidor web** (Tomcat) quando o endpoint é **bloqueante**.

O que você consegue mostrar:
- Quando o número de requisições concorrentes > `max-threads`, a latência sobe (fila) e o throughput estagna.
- Com `accept-count` baixo, você começa a ver rejeição/timeouts.
- A diferença entre trabalho **I/O-bound bloqueante** (sleep) e **CPU-bound** (loop pesado) no mesmo pool de threads.

## Como rodar
```bash
docker compose up --build
```

App: `http://localhost:8080`

## Endpoints
- `GET /blocking?sleepMs=200`  -> simula I/O bloqueante (segura thread)
- `GET /cpu?work=1500000`      -> simula CPU-bound (segura thread e CPU)
- Actuator:
  - `GET /actuator/metrics/http.server.requests`
  - `GET /actuator/metrics/tomcat.threads.current`
  - `GET /actuator/metrics/tomcat.threads.busy`
  - `GET /actuator/threaddump`

## Rodar carga (k6)
### Local k6
```bash
k6 run k6/ramp_blocking.js
k6 run k6/ramp_cpu.js
```

### k6 via Docker
```bash
docker run --rm -i --network host grafana/k6 run - < k6/ramp_blocking.js
docker run --rm -i --network host grafana/k6 run - < k6/ramp_cpu.js
```

## Ajustar gargalo de threads
No `application.yml`:
- `server.tomcat.threads.max` (ex.: 20)
- `server.tomcat.accept-count` (ex.: 50)
- `server.tomcat.connection-timeout` (ex.: 2s)

Experimento recomendado:
1) `max=20` e rode `ramp_blocking.js` com 50->200->500 VUs: p95 sobe e RPS estagna.
2) Acompanhe `tomcat.threads.busy` (deve grudar perto de 20).
3) Repita com `max=200` e compare.
