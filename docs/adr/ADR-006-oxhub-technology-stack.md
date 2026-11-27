# ADR-006: OXHUB & OX Engine Platform Technology Stack

- **Status**: ACCEPTED (Canonical copy of `oenexa-architecture/adrs/ADR-006-oxhub-technology-stack.md`)
- **Frontend**: Next.js 15 + React 19 + TypeScript + TailwindCSS + TanStack Query
- **Backend (`ox-*`)**: Go 1.23+/1.26 (REST/OpenAPI 3.1 + gRPC/Protobuf v3)
- **Persistence & Cache**: PostgreSQL 17 (`ox_platform` via PgBouncer) + Redis 7 (`oenexa-redis`)
- **Edge & Containers**: Caddy TLS Reverse Proxy + Docker (`oenexa-net`), Git bare storage + Smart HTTP/SSH
- **Domain Isolation**: Interoperates with Java/Spring Boot business services (`oenexa-ai-core`, etc.) via APIs only (`ADR-002`, `ADR-004`).
