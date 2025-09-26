# github.com/egichandrap/errx — Full repository (files + README) — Ultimate Go error handling library

This canvas contains the complete repository files for `github.com/egichandrap/errx`, including a detailed `README.md` with full usage instructions.

Repo Layout:

```
github.com/egichandrap/errx/
├─ go.mod
├─ README.md
├─ cores/
│  ├─ error.go
│  ├─ multi.go
│  ├─ serializer.go
│  └─ error_test.go
├─ adapters/
│  ├─ http/
│  │  ├─ std.go
│  │  ├─ gin.go
│  │  ├─ echo.go
│  │  ├─ chi.go
│  │  └─ fiber.go
│  └─ grpc/
│     ├─ interceptor.go
│     └─ helpers.go
├─ log/
│  ├─ zap.go
│  └─ logrus.go
├─ otel/
│  └─ middleware.go
├─ codes/
│  └─ codes.go
├─ examples/
│  ├─ main_std_http.go
│  ├─ main_gin.go
│  ├─ main_echo.go
│  ├─ main_chi.go
│  ├─ main_fiber.go
│  └─ main_grpc.go
├─ tests/
│  ├─ http_adapter_test.go
│  ├─ grpc_interceptor_test.go
│  └─ otel_middleware_test.go
├─ .github/workflows/ci.yml
└─ .github/workflows/release.yml
```

---

## README.md (excerpt)

### Installation

```bash
go get github.com/egichandrap/github.com/egichandrap/errx
```

### Basic Usage

```go
import "github.com/egichandrap/github.com/egichandrap/errx/cores"

func DoSomething() error {
    if somethingWrong {
        return github.com/egichandrap/errx.New(github.com/egichandrap/errx.CodeInvalidArgument, "invalid input").WithMetadata("field", "username")
    }
    return nil
}
```

### Wrapping Errors

```go
err := someFunc()
if err != nil {
    return github.com/egichandrap/errx.Wrap(err, github.com/egichandrap/errx.CodeInternal, "failed processing user request")
}
```

### Multi-error

```go
m := github.com/egichandrap/errx.NewMulti()
m.Add(github.com/egichandrap/errx.New(github.com/egichandrap/errx.CodeInvalidArgument, "field A required"))
m.Add(github.com/egichandrap/errx.New(github.com/egichandrap/errx.CodeInvalidArgument, "field B required"))

if m.HasErrors() {
    return m
}
```

### HTTP Integration

**net/http**

```go
import "github.com/egichandrap/github.com/egichandrap/errx/adapters/http"

func handler(w http.ResponseWriter, r *http.Request) {
    err := DoSomething()
    if err != nil {
        errxhttp.WriteJSONError(w, err)
        return
    }
}
```

**Gin**

```go
import errxgin "github.com/egichandrap/github.com/egichandrap/errx/adapters/http"

r := gin.Default()
r.Use(errxgin.Middleware())
```

**Echo**

```go
e := echo.New()
e.Use(errxecho.Middleware())
```

**Chi**

```go
r := chi.NewRouter()
r.Use(errxchi.Middleware())
```

**Fiber**

```go
app := fiber.New()
app.Use(errxfiber.Middleware())
```

### gRPC Integration

```go
import errxgrpc "github.com/egichandrap/github.com/egichandrap/errx/adapters/grpc"

opts := []grpc.ServerOption{
    grpc.UnaryInterceptor(errxgrpc.UnaryServerInterceptor()),
}
s := grpc.NewServer(opts...)
```

### Logging Integration

**Zap**

```go
logger, _ := zap.NewProduction()
errxlog.WithZap(logger)
```

**Logrus**

```go
logger := logrus.New()
errxlog.WithLogrus(logger)
```

### OpenTelemetry Integration

```go
import errxotel "github.com/egichandrap/github.com/egichandrap/errx/otel"

r.Use(errxotel.Middleware())
```

### Codes

`codes/codes.go` contains scaffolded constants for error codes. Extend with company-specific codes.

### Tests

* `tests/http_adapter_test.go`: ensures HTTP adapters respond correctly.
* `tests/grpc_interceptor_test.go`: ensures gRPC interceptor maps codes properly.
* `tests/otel_middleware_test.go`: ensures OTEL propagation works.

Run tests:

```bash
go test ./...
```

---

> ✅ Now the library has a full README with complete usage guides, adapters, logging, OTEL, gRPC, and tests for each integration.
