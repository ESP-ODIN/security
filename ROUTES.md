# API Routes

All authenticated routes require a valid JWT issued by the Auth service, sent as `Authorization: Bearer <token>`. The JWT is validated against the Auth service's JWKS endpoint.

Admin routes additionally require the caller's user ID to be listed in the `ADMIN_USER_IDS` environment variable.

Swagger UI is available at `/swagger/index.html` when the server is running.

---

## POST /api/v1/agents/{id}/versions (authenticated)

Submit a new agent version for the security pipeline (normalize, quarantine, analyze, smoke test, sandbox). Idempotent via `Idempotency-Key` header.

**Path parameters:**

| Param | Type | Rules |
| --- | --- | --- |
| `id` | string | Required. Agent UUID. |

**Headers:**

| Header | Rules |
| --- | --- |
| `Idempotency-Key` | Optional. Prevents duplicate pipeline runs for the same submission. |

**Responses:**

| Status | Description |
| --- | --- |
| `202 Accepted` | Returns `{ "agent_id", "idempotency_key", "status": "accepted", "message" }`. |
| `400 Bad Request` | Invalid agent ID. |
| `401 Unauthorized` | Missing or invalid JWT. |
| `500 Internal Server Error` | Unexpected error. |

---

## GET /api/v1/agents/{id}/versions/{versionId}/security (authenticated)

Get the pipeline status for a version (current step, decision).

**Path parameters:**

| Param | Type | Rules |
| --- | --- | --- |
| `id` | string | Required. Agent UUID. |
| `versionId` | string | Required. Version UUID. |

**Responses:**

| Status | Description |
| --- | --- |
| `200 OK` | Returns `{ "agent_id", "version_id", "step", "decision" }`. |
| `400 Bad Request` | Invalid UUID format. |
| `401 Unauthorized` | Missing or invalid JWT. |
| `404 Not Found` | Version not found. |
| `500 Internal Server Error` | Unexpected error. |

---

## GET /api/v1/agents/{id}/versions/{versionId}/security/report (authenticated)

Get the detailed analysis report (secrets, vulnerabilities, observed sandbox access).

**Path parameters:**

| Param | Type | Rules |
| --- | --- | --- |
| `id` | string | Required. Agent UUID. |
| `versionId` | string | Required. Version UUID. |

**Responses:**

| Status | Description |
| --- | --- |
| `200 OK` | Returns `{ "agent_id", "version_id", "secrets": [...], "vulnerabilities": [...], "sandbox_access": [...] }`. |
| `400 Bad Request` | Invalid UUID format. |
| `401 Unauthorized` | Missing or invalid JWT. |
| `404 Not Found` | Version not found. |
| `500 Internal Server Error` | Unexpected error. |

---

## GET /api/v1/agents/{id}/versions/{versionId}/permissions (authenticated)

List permissions declared in a version's manifest.

**Path parameters:**

| Param | Type | Rules |
| --- | --- | --- |
| `id` | string | Required. Agent UUID. |
| `versionId` | string | Required. Version UUID. |

**Responses:**

| Status | Description |
| --- | --- |
| `200 OK` | Returns `{ "agent_id", "version_id", "permissions": [...] }`. |
| `400 Bad Request` | Invalid UUID format. |
| `401 Unauthorized` | Missing or invalid JWT. |
| `404 Not Found` | Version not found. |
| `500 Internal Server Error` | Unexpected error. |

---

## GET /api/v1/admin/security/agents (admin)

Admin view of agents with their latest security pipeline status. Each entry shows the agent name, latest version, pipeline status, admin decision, and date. Supports status filter and pagination.

**Query parameters:**

| Param | Type | Rules |
| --- | --- | --- |
| `status` | string | Optional. Filter by pipeline status (e.g. `manual_review`, `approved`, `rejected`). |
| `page` | int | Optional. Page number, default 1. |
| `limit` | int | Optional. Items per page, default 20, max 100. |

**Responses:**

| Status | Description |
| --- | --- |
| `200 OK` | Returns `{ "data": [...], "total": n, "page": 1, "limit": 20 }`. Each item: `agent_id`, `agent_name`, `latest_version`, `status`, `decision`, `decided_by`, `created_at`. |
| `401 Unauthorized` | Missing or invalid JWT. |
| `403 Forbidden` | Caller is not in `ADMIN_USER_IDS`. |
| `500 Internal Server Error` | Unexpected error. |

---

## GET /api/v1/admin/security/pipeline-runs (admin)

List security pipeline runs, typically those awaiting manual review.

**Query parameters:**

| Param | Type | Rules |
| --- | --- | --- |
| `status` | string | Optional. Filter by status, default `manual_review`. |

**Responses:**

| Status | Description |
| --- | --- |
| `200 OK` | Returns `{ "status": "...", "runs": [...] }`. |
| `401 Unauthorized` | Missing or invalid JWT. |
| `403 Forbidden` | Caller is not in `ADMIN_USER_IDS`. |
| `500 Internal Server Error` | Unexpected error. |

---

## PUT /api/v1/admin/security/pipeline-runs/{runId}/decision (admin)

Record a manual decision (approved/rejected) for a pipeline run. The reason and admin ID are stored for audit.

**Path parameters:**

| Param | Type | Rules |
| --- | --- | --- |
| `runId` | string | Required. Pipeline run UUID. |

**Body:**

| Field | Type | Rules |
| --- | --- | --- |
| `decision` | string | Required. `approved` or `rejected`. |
| `reason` | string | Required. Free-text justification. |

**Responses:**

| Status | Description |
| --- | --- |
| `200 OK` | Returns `{ "run_id", "decision", "reason", "decided_by" }`. |
| `400 Bad Request` | Missing or invalid decision/reason. |
| `401 Unauthorized` | Missing or invalid JWT. |
| `403 Forbidden` | Caller is not in `ADMIN_USER_IDS`. |
| `404 Not Found` | Pipeline run not found. |
| `413 Request Entity Too Large` | Body exceeds 1 MiB. |
| `500 Internal Server Error` | Unexpected error. |

---

## GET /health

Liveness check.

**Responses:**

| Status | Description |
| --- | --- |
| `200 OK` | Service is alive. |

---

## GET /ready

Readiness check (database connectivity).

**Responses:**

| Status | Description |
| --- | --- |
| `200 OK` | Service is ready. |
| `503 Service Unavailable` | Database unreachable. |
