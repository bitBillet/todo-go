package main

import (
	"context"
	"fmt"
	core_logger "github.com/bitBillet/todo-go/internal/core/logger"
	core_postgres_pool "github.com/bitBillet/todo-go/internal/core/repository/postgres/pool"
	core_http_middleware "github.com/bitBillet/todo-go/internal/core/transport/http/middleware"
	core_http_server "github.com/bitBillet/todo-go/internal/core/transport/http/server"
	user_postgres_repository "github.com/bitBillet/todo-go/internal/features/users/repository/postgres"
	user_service "github.com/bitBillet/todo-go/internal/features/users/service"
	users_transport_http "github.com/bitBillet/todo-go/internal/features/users/transport/http"
	"go.uber.org/zap"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer cancel()

	logger, err := core_logger.NewLogger(core_logger.NewConfigMust())
	if err != nil {
		fmt.Println("Error initializing logger: ", err)
		os.Exit(1)
	}
	defer logger.Close()

	pool, err := core_postgres_pool.NewConnectionPool(
		ctx,
		core_postgres_pool.NewConfigMust(),
	)
	if err != nil {
		logger.Fatal("failed to initialize postgres pool", zap.Error(err))
	}

	defer pool.Close()
	logger.Debug("Initialize feature", zap.String("feature", "users"))
	userRepository := user_postgres_repository.NewUserRepository(pool)
	userService := user_service.NewUserService(userRepository)
	usersTransportHttp := users_transport_http.NewUsersHttpHandler(userService)
	logger.Info("Initializing HTTP server")
	httpServer := core_http_server.NewHttpServer(
		core_http_server.NewConfigMust(),
		logger,
		core_http_middleware.RequestId(),
		core_http_middleware.Logger(logger),
		core_http_middleware.Panic(),
		core_http_middleware.Trace(),
	)

	apiVersionRouter := core_http_server.NewApiVersionRouter(core_http_server.ApiVersion1)
	apiVersionRouter.RegisterRoutes(usersTransportHttp.Routes()...)

	httpServer.RegisterApiRouters(apiVersionRouter)

	if err := httpServer.Run(ctx); err != nil {
		logger.Error("Http server run error", zap.Error(err))
	}
}
