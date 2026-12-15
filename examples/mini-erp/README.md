# Mini ERP: parts inventory and sales

Run the mini ERP to see how a parts counter can use
DevEngine's HTTP server, routing, health checks and shutdown handling.
The example owns the stock rules. Receive 10 filters, sell 3 and try to
sell 8 more. The last sale returns HTTP 409 and the balance stays at 7.

```sh
# From the repository root with Go 1.27.5 or newer
go test -v ./examples/mini-erp
go run ./examples/mini-erp
```

This is a standalone teaching example with synthetic data. State is held
in memory and resets on restart. It has no authentication or fiscal processing.

## Try it from another terminal

```sh
base=http://127.0.0.1:8080
curl "$base/healthz"
curl -X PUT "$base/parts/F01"
curl -X POST "$base/parts/F01/receive?qty=10"
curl -X POST "$base/parts/F01/sell?qty=3"
curl -i -X POST "$base/parts/F01/sell?qty=8"
curl "$base/parts/F01"
```

Expected final response: `{"SKU":"F01","Stock":7,"Sold":3}`.
Repeated PUT requests preserve the balance. Each POST is a new movement.
Quantities must be positive integers and stock cannot exceed 1,000,000 per SKU.
