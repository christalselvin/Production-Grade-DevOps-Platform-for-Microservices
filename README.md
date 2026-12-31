# Building four microservices with Jenkins and Docker Compose

[![Checks](https://github.com/christalselvin/Production-Grade-DevOps-Platform-for-Microservices/actions/workflows/checks.yml/badge.svg)](https://github.com/christalselvin/Production-Grade-DevOps-Platform-for-Microservices/actions/workflows/checks.yml)

A portfolio lab for building services written in four languages and running them together with RabbitMQ. The repository includes service code, container definitions, a Jenkins build pipeline and a separate Terraform example.

## Service map

| Service | Runtime | Build or runtime detail |
| --- | --- | --- |
| [Users](user-service/) | Node.js | npm dependencies · port 3001 |
| [Products](product-service/) | Python | Virtual environment and requirements · port 3002 |
| [Orders](order-service/) | Java | Maven package · port 3003 |
| [Payments](payment-service/) | Go | Compiled binary · depends on RabbitMQ |

## Build pipeline

The [Jenkinsfile](Jenkinsfile) prepares each service in its own directory before building the Compose images. The final stage calls the standalone `docker-compose` command. The local commands below use Compose v2.

```mermaid
flowchart TD
  A[Jenkins workspace] --> B[Maven package]
  B --> C[Go build]
  C --> D[Python dependencies]
  D --> E[npm install]
  E --> F[Compose image build]
  F --> G[Local runtime checks outside Jenkins]
```

## Inspect and run locally

Use an isolated development machine with Docker and Compose v2. The [Compose configuration](docker-compose.yml) publishes only on localhost. Both the consumer and the broker read a temporary password from the same environment. Set it once per session and keep it until the stack is stopped.

```sh
export RABBITMQ_PASSWORD="$(openssl rand -hex 24)"
docker compose config --quiet
docker compose build
docker compose up -d
docker compose ps
docker compose exec rabbitmq rabbitmq-diagnostics -q ping
docker compose logs --tail=50 payment-service
```

Check broker readiness separately from container startup. If the payment service starts before the broker accepts connections, inspect both logs and check the broker hostname and credentials. Stop the local stack with `docker compose down`.

## Implementation status

- **Included** — four services, Dockerfiles, Compose networking, RabbitMQ, Jenkins build stages and [Terraform configuration](Terraform/).
- **Next steps** — expand the existing smoke tests and add service health checks, use a managed secrets store for hosted environments and publish immutable image tags.
- **Longer-term design** — Kubernetes, Argo CD, automated rollouts and distributed tracing. These are goals for this lab.

[Christal Selvin](https://github.com/christalselvin) · [LinkedIn](https://www.linkedin.com/in/christal4/)
