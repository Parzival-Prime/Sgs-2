package main

import (
	"context"
	"errors"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/trace"

	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	prometheusExporter "go.opentelemetry.io/otel/exporters/prometheus"
)

func setupOTELsdk(ctx context.Context) (func(context.Context) error, error) {
	var shutdownFuncs []func(context.Context) error
	var err error

	shutdown := func(context.Context) error {
		var err error
		for _, fn := range shutdownFuncs {
			err = errors.Join(err, fn(ctx))
		}
		shutdownFuncs = nil
		return err
	}

	handlerErr := func(inErr error) {
		err = errors.Join(inErr, shutdown(ctx))
	}

	// Setup Propagator
	prop := newPorpagator()
	otel.SetTextMapPropagator(prop)

	// setup trace provider
	tracerProvider, err := newTraceProvider()
	if err != nil {
		handlerErr(err)
		return shutdown, err
	}
	shutdownFuncs = append(shutdownFuncs, tracerProvider.Shutdown)
	otel.SetTracerProvider(tracerProvider)

	// setup metrics provider
	metricsProvider, err := newMeterProvider()
	if err != nil {
		handlerErr(err)
		return shutdown, err
	}
	shutdownFuncs = append(shutdownFuncs, metricsProvider.Shutdown)
	otel.SetMeterProvider(metricsProvider)

	//setup logs provider
	logsProvider, err := newLogsProvider()
	if err != nil {
		handlerErr(err)
		return shutdown, err
	}
	shutdownFuncs = append(shutdownFuncs, logsProvider.Shutdown)
	otel.SetLoggerProvider(logsProvider)

	return shutdown, err
}

func newPorpagator() propagation.TextMapPropagator {
	return propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	)
}

func newTraceProvider() (*trace.TracerProvider, error) {
	traceExporter, err := otlptracehttp.New(context.Background())
	if err != nil {
		return nil, err
	}

	tracerProvider := trace.NewTracerProvider(
		trace.WithBatcher(traceExporter,
		trace.WithBatchTimeout(time.Second)),
	)
	return tracerProvider, nil
}

func newMeterProvider() (*metric.MeterProvider, error) {
	metricsExporter, err := prometheusExporter.New()
	if err != nil {
		return nil, err
	}

	meterProvider := metric.NewMeterProvider(
		metric.WithReader(metricsExporter),
	)

	return meterProvider, nil
} 

func newLogsProvider() (*log.LoggerProvider, error) {
	logExporter, err := otlploghttp.New(context.Background())
	if err != nil {
		return nil, err
	}

	loggerProvider := log.NewLoggerProvider(
		log.WithProcessor(log.NewBatchProcessor(logExporter)),
	)
	return loggerProvider, nil
}
