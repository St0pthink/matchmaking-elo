package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"

	"github.com/St0pthink/matchmaking-elo/match-service/config"
	server "github.com/St0pthink/matchmaking-elo/match-service/internal/api"
	"github.com/St0pthink/matchmaking-elo/match-service/internal/consumer"
	"github.com/St0pthink/matchmaking-elo/match-service/internal/pb/match_api"
	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func AppRun(cfg *config.Config, api *server.MatchServiceAPI, makeMatchConsumer *consumer.MakeMatchConsumer) {
	go makeMatchConsumer.Consume(context.Background())
	go func() {
		if err := runGRPCServer(cfg.Server.GRPCAddr, api); err != nil {
			panic(fmt.Errorf("failed to run gRPC server: %v", err))
		}
	}()

	if err := runGatewayServer(cfg.Server); err != nil {
		panic(fmt.Errorf("failed to run gateway server: %v", err))
	}
}

func runGRPCServer(addr string, api *server.MatchServiceAPI) error {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}

	s := grpc.NewServer()
	match_api.RegisterMatchServiceServer(s, api)

	slog.Info("gRPC server listening on " + addr)
	return s.Serve(lis)
}

func runGatewayServer(cfg config.ServerConfig) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	swaggerPath := os.Getenv("swaggerPath")
	if _, err := os.Stat(swaggerPath); err != nil {
		return fmt.Errorf("swagger file not found: %s", swaggerPath)
	}

	r := chi.NewRouter()
	r.Get("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, swaggerPath)
	})

	r.Get("/docs/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger.json"),
	))

	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDisableServiceConfig(),
	}

	err := match_api.RegisterMatchServiceHandlerFromEndpoint(ctx, mux, cfg.GRPCAddr, opts)
	if err != nil {
		return err
	}

	r.Mount("/", mux)

	slog.Info("gRPC-Gateway server listening on " + cfg.HTTPAddr)
	return http.ListenAndServe(cfg.HTTPAddr, r)
}
