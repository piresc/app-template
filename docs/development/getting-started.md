# Add a Service in 5 Steps

This guide shows how to add a new backend service (e.g. `invoice`) by following the same pattern as `widget`.

## Prerequisites

- Go 1.23+
- `buf` for proto generation: `go install github.com/bufbuild/buf/cmd/buf@latest`
- Docker + Docker Compose for local dev

---

## Step 1 — Copy the widget service and rename

```bash
cp -r internal/widget internal/invoice
cp -r proto/widget    proto/invoice

# Rename all occurrences of "widget"/"Widget" to "invoice"/"Invoice"
find internal/invoice proto/invoice -type f | xargs sed -i \
  -e 's/widget/invoice/g' \
  -e 's/Widget/Invoice/g' \
  -e 's/widgetv1/invoicev1/g'

# Rename go_package option in proto
sed -i 's|proto/widget/v1;widgetv1|proto/invoice/v1;invoicev1|' \
  proto/invoice/v1/invoice.proto
```

Also copy the migration seed:

```bash
cp -r db/migrations/widget db/migrations/invoice
```

---

## Step 2 — Write the proto and generate code

Edit `proto/invoice/v1/invoice.proto` to define your RPC surface and messages.

Then regenerate:

```bash
make proto
```

Generated files land in `proto/invoice/v1/`.

---

## Step 3 — Fill usecase, repository, and migration

1. `internal/invoice/model/model.go` — define the domain model.
2. `internal/invoice/repository/repository.go` — SQL queries against the DB.
3. `internal/invoice/usecase/usecase.go` — business logic; call repository + external gateways.
4. `db/migrations/invoice/000001_init.up.sql` — create table(s).
5. `internal/invoice/constants/errors.go` — typed error sentinels:

```go
var (
    ErrInvoiceNotFound = apperror.NotFound("invoice not found")
    ErrInvoiceDuplicate = apperror.Conflict("invoice already exists")
)
```

---

## Step 4 — Wire the gRPC entry point

Create `cmd/invoice/main.go` following the same pattern as `cmd/widget/main.go`:

```go
func main() {
    app, err := bootstrap.NewGRPCService[usecase.InvoiceConfig]("invoice")
    // ... wire repo, usecase, handler
    app.RegisterService(h.Register)
    app.Run()
}
```

Add `config/local/invoice.yaml` (copy `widget.yaml`, change ports).

---

## Step 5 — Register in gateway and docker-compose

**Gateway route** — add to `internal/gateway/handler/routes.go`:

```go
invoiceGRPC := invoicev1.NewInvoiceServiceClient(app.GRPCConn("invoice"))
invoiceH := handler.NewInvoiceHandler(invoiceGRPC)

usr.GET("/invoices",      invoiceH.List)
usr.GET("/invoices/:id",  invoiceH.Get)
usr.POST("/invoices",     invoiceH.Create)
admin.PUT("/invoices/:id", invoiceH.Update)
```

Also add the gRPC client entry to `config/local/gateway.yaml`:

```yaml
grpc_clients:
  invoice:
    address: localhost:9003
    timeout: 10s
```

**docker-compose** — add to `deploy/local/docker-compose.yml`:

```yaml
postgres-invoice:
  image: postgres:16-alpine
  environment:
    POSTGRES_USER: postgres
    POSTGRES_DB: invoice_db
  ports: ["5435:5432"]
  healthcheck: { ... }

invoice:
  build: { context: ../.., dockerfile: cmd/invoice/Dockerfile }
  environment:
    DB_HOST: postgres-invoice
    # ...
  ports: ["9003:9003"]
  depends_on:
    postgres-invoice: { condition: service_healthy }
```

---

## Running locally

```bash
# Start all infra + services
make docker-up

# Verify gateway health
curl localhost:8080/health
curl localhost:8080/health/deep

# Request an OTP (triggers the whole auth flow)
curl -X POST localhost:8080/auth/otp/request \
  -H 'Content-Type: application/json' \
  -d '{"email":"dev@example.com"}'
```
