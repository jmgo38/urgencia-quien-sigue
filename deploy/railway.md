# Deploy en Railway (api + camas-sim)

Se recomienda **dos servicios** con la **misma imagen** (Dockerfile del repo):

| Servicio Railway | Arranque | Variables |
| --- | --- | --- |
| `camas-sim` | `deploy/railway-start.sh` si el nombre contiene `camas` | `PORT` (lo pone Railway) |
| `api` | mismo entrypoint → `/usr/local/bin/api` | `PORT`, `CAMAS_URL` → URL interna de camas |

No hace falta start command custom si el servicio se llama `camas-sim` / `api`.

La API escucha `$PORT` y llama a `$CAMAS_URL` (`POST /asignar`, `GET /estado`).

## Prerrequisito: CLI

```bash
railway whoami
# Si falla:
railway login
```

No se guardan tokens en el repo. Tras el login, continúa en este directorio.

## Pasos

1. Login (si hace falta): `railway login`
2. Crear proyecto: `railway init` (o “New Project” en el dashboard y link al repo `jmgo38/urgencia-quien-sigue`).
3. **Servicio camas-sim**
   - Settings → Build: Dockerfile
   - Start command: `/usr/local/bin/camas-sim -rapido`
   - Generar dominio **privado** (o público si quieres probar `/estado`)
4. **Servicio api**
   - Misma imagen / mismo repo
   - Start command vacío o `/usr/local/bin/api`
   - Variable: `CAMAS_URL=http://<nombre-interno-camas>.railway.internal:${PORT}`  
     (en el dashboard, usa la referencia de variable del servicio camas si está disponible, p. ej. `http://${{camas-sim.RAILWAY_PRIVATE_DOMAIN}}:${{camas-sim.PORT}}`)
   - Healthcheck: `/health` (ya en `railway.toml`)
   - Generar dominio **público** para la API
5. Deploy ambos servicios y probar:

```bash
curl -s https://<api-public>.up.railway.app/health
```

## Alternativa un solo servicio

Solo API sin camas reales: no definas `CAMAS_URL` (queda `http://127.0.0.1:8081` y fallará la asignación de box). Para el desafío completo hace falta el segundo servicio.

## Local vs Railway

| | Local Compose | Railway |
| --- | --- | --- |
| API host | `:9080` | `$PORT` público |
| Camas host | `:9081` | `$PORT` del servicio camas |
| Link | `http://camas-sim:8081` | `CAMAS_URL` privado |
