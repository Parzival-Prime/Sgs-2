package main

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	ametric "go.opentelemetry.io/otel/metric"
)

type (
	user struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}
)

var (
	userCreatedCounter  ametric.Int64Counter
	userDeletedCounter  ametric.Int64Counter
	httpRequestCounter  ametric.Int64Counter
	httpRequestDuration ametric.Float64Histogram
	createUserDuration  ametric.Float64Histogram
	updateUserDuration  ametric.Float64Histogram
)

var (
	users  = map[int]user{}
	seq    = 1
	lock   = sync.Mutex{}
	meter  = otel.Meter("user-api")
	tracer = otel.Tracer("user-api")
	logger = otelslog.NewLogger("user-api")
)

// Metric Instrumentation
func initMetrics() error {
	// exporter, err := prometheusExporter.New()
	// if err != nil {
	// 	return err
	// }

	// provider := metric.NewMeterProvider(
	// 	metric.WithReader(exporter),
	// )

	// otel.SetMeterProvider(provider)

	var err error

	userCreatedCounter, err = meter.Int64Counter(
		"users_created_total",
	)
	if err != nil {
		return err
	}

	userDeletedCounter, err = meter.Int64Counter(
		"users_deleted_counter",
	)
	if err != nil {
		return err
	}

	httpRequestCounter, err = meter.Int64Counter(
		"http_total_requests",
	)
	if err != nil {
		return err
	}

	httpRequestDuration, err = meter.Float64Histogram(
		"http_request_latency_ms",
	)
	if err != nil {
		return err
	}

	createUserDuration, err = meter.Float64Histogram(
		"user_create_duration_ms",
	)
	if err != nil {
		return err
	}

	updateUserDuration, err = meter.Float64Histogram(
		"user_update_duration_ms",
	)
	if err != nil {
		return err
	}

	return nil
}

// bindUser binds the JSON request body and requires a non-blank name.
func bindUser(c *echo.Context) (user, error) {
	var u user
	if err := c.Bind(&u); err != nil {
		return u, err
	}
	if strings.TrimSpace(u.Name) == "" {
		return u, echo.NewHTTPError(http.StatusBadRequest, "name is required")
	}
	return u, nil
}

func userID(c *echo.Context) (int, error) {
	id, err := echo.PathParam[int](c, "id")
	if err != nil {
		return 0, echo.NewHTTPError(http.StatusBadRequest, "invalid user id")
	}
	return id, nil
}

// func New Server Creation function
func newServer() *echo.Echo {
	e := echo.New()

	// Middleware
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			start := time.Now()
			err := next(c)
			status := http.StatusInternalServerError

			if err != nil {
				var sc echo.HTTPStatusCoder
				if errors.As(err, &sc) {
					status = sc.StatusCode()
				}
			} else if resp, uErr := echo.UnwrapResponse(c.Response()); uErr == nil {
				status = resp.Status
			}

			duration := float64(time.Since(start).Milliseconds())

			httpRequestDuration.Record(
				c.Request().Context(),
				duration,
				ametric.WithAttributes(
					attribute.String("method", c.Request().Method),
					attribute.Int("status", status),
					attribute.String("route", c.Path()),
				),
			)

			httpRequestCounter.Add(
				context.Background(),
				1,
				ametric.WithAttributes(

					attribute.String("method", c.Request().Method),
					attribute.Int("status", status),
					attribute.String("route", c.Path()),
				),
			)

			return err
		}
	})
	// e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
	// 	AllowOrigins: []string{"http://localhost:3000"},
	// 	AllowMethods: []string{
	// 		http.MethodGet,
	// 		http.MethodPost,
	// 		http.MethodDelete,
	// 		http.MethodPut,
	// 	},
	// 	AllowHeaders: []string{
	// 		echo.HeaderOrigin,
	// 		echo.HeaderContentType,
	// 		echo.HeaderAccept,
	// 	},
	// }))

	//Routes
	e.GET("/api/metrics", echo.WrapHandler(promhttp.Handler()))
	e.GET("/api/users", GetAllUsers)
	e.POST("/api/users", CreateUser)
	e.GET("/api/users/:id", GetUser)
	e.PUT("/api/users/:id", UpdateUser)
	e.DELETE("/api/users/:id", DeleteUser)

	return e
}

// Main Function
func main() {
	otelShutdown, err := setupOTELsdk(context.Background())
	if err != nil {
		panic(err)
	}

	defer func() {
		err = errors.Join(err, otelShutdown(context.Background()))
	}()

	initErr := initMetrics()
	if initErr != nil {
		panic(initErr)
	}

	e := newServer()

	// Start Server
	sc := echo.StartConfig{Address: ":8000"}
	if err := sc.Start(context.Background(), e); err != nil {
		logger.Error("failed to start server", "error", err)
	}
}
