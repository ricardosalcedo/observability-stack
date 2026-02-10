package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
)

var (
	httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "endpoint", "status"},
	)
	
	httpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "endpoint", "status"},
	)
)

func init() {
	prometheus.MustRegister(httpRequestsTotal)
	prometheus.MustRegister(httpRequestDuration)
}

func initTracer() {
	ctx := context.Background()
	
	endpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if endpoint == "" {
		endpoint = "http://localhost:4318"
	}
	
	exporter, err := otlptracehttp.New(ctx,
		otlptracehttp.WithEndpoint(endpoint),
		otlptracehttp.WithInsecure(),
	)
	if err != nil {
		log.Fatal("Failed to create OTLP trace exporter:", err)
	}
	
	resource := resource.NewWithAttributes(
		semconv.SchemaURL,
		semconv.ServiceName("go-gin-app"),
		semconv.ServiceVersion("1.0.0"),
	)
	
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(resource),
	)
	
	otel.SetTracerProvider(tp)
}

func prometheusMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		
		c.Next()
		
		duration := time.Since(start).Seconds()
		status := fmt.Sprintf("%d", c.Writer.Status())
		
		httpRequestsTotal.WithLabelValues(c.Request.Method, c.FullPath(), status).Inc()
		httpRequestDuration.WithLabelValues(c.Request.Method, c.FullPath(), status).Observe(duration)
	}
}

func setupRoutes(r *gin.Engine, initTrace bool) {
	if initTrace {
		initTracer()
		r.Use(otelgin.Middleware("go-gin-app"))
	}
	r.Use(prometheusMiddleware())
	
	r.GET("/", func(c *gin.Context) {
		var span interface{}
		if initTrace {
			tracer := otel.Tracer("go-gin-app")
			_, span = tracer.Start(c.Request.Context(), "hello_endpoint")
			defer span.(interface{ End() }).End()
		}
		
		c.JSON(http.StatusOK, gin.H{
			"message":   "Hello from Go Gin app!",
			"service":   "go-gin-app",
			"timestamp": time.Now().Unix(),
		})
	})
	
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "go-gin-app",
		})
	})
	
	r.GET("/slow", func(c *gin.Context) {
		var span interface{}
		if initTrace {
			tracer := otel.Tracer("go-gin-app")
			_, span = tracer.Start(c.Request.Context(), "slow_endpoint")
			defer span.(interface{ End() }).End()
		}
		
		delay := time.Duration(rand.Intn(2000)+500) * time.Millisecond
		if initTrace && span != nil {
			// Set attribute if we have a span
			if s, ok := span.(interface{ SetAttributes(...attribute.KeyValue) }); ok {
				s.SetAttributes(attribute.Float64("delay_seconds", delay.Seconds()))
			}
		}
		
		time.Sleep(delay)
		
		c.JSON(http.StatusOK, gin.H{
			"message": "Slow response",
			"delay":   delay.Seconds(),
		})
	})
	
	r.GET("/error", func(c *gin.Context) {
		var span interface{}
		if initTrace {
			tracer := otel.Tracer("go-gin-app")
			_, span = tracer.Start(c.Request.Context(), "error_endpoint")
			defer span.(interface{ End() }).End()
		}
		
		if rand.Float32() < 0.3 {
			if initTrace && span != nil {
				if s, ok := span.(interface{ SetAttributes(...attribute.KeyValue) }); ok {
					s.SetAttributes(attribute.Bool("error", true))
				}
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Random server error"})
			return
		}
		
		c.JSON(http.StatusOK, gin.H{"message": "Success!"})
	})
	
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()
	
	setupRoutes(r, true)
	
	port := ":3003"
	log.Println("Starting Go Gin app on" + port)
	r.Run(port)
}
