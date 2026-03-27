// Product Catalog Service entry point.
//
// This service manages products and their pricing using DDD, CQRS, and the
// Golden Mutation Pattern with Cloud Spanner as the primary data store.
package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"cloud.google.com/go/spanner"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/web007-spec/product-catalog-service/internal/pkg/clock"
	"github.com/web007-spec/product-catalog-service/internal/services"
	pb "github.com/web007-spec/product-catalog-service/proto/product/v1"
)

const (
	defaultPort     = "50051"
	defaultDatabase = "projects/product-catalog/instances/main/databases/catalog"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Configuration from environment variables.
	port := getEnv("GRPC_PORT", defaultPort)
	database := getEnv("SPANNER_DATABASE", defaultDatabase)

	// Override emulator host for local development.
	if emulatorHost := os.Getenv("SPANNER_EMULATOR_HOST"); emulatorHost != "" {
		log.Printf("Using Spanner emulator at %s", emulatorHost)
	}

	// Create Spanner client.
	spannerClient, err := spanner.NewClient(ctx, database)
	if err != nil {
		log.Fatalf("Failed to create Spanner client: %v", err)
	}
	defer spannerClient.Close()

	// Wire dependencies.
	clk := clock.RealClock{}
	opts := services.NewOptions(spannerClient, clk)

	// Create gRPC server.
	grpcServer := grpc.NewServer()
	pb.RegisterProductServiceServer(grpcServer, opts.Handler)

	// Enable gRPC server reflection for debugging (e.g., grpcurl, grpcui).
	reflection.Register(grpcServer)

	// Start listening.
	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		log.Fatalf("Failed to listen on port %s: %v", port, err)
	}

	log.Printf("Product Catalog Service listening on :%s", port)

	// Graceful shutdown.
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Println("Shutting down gRPC server...")
		grpcServer.GracefulStop()
		cancel()
	}()

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("gRPC server failed: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}
