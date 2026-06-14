package main

import (
	"context"
	"fmt"
	core_logger "github.com/bitBillet/todo-go/internal/core/logger"
	core_http_middleware "github.com/bitBillet/todo-go/internal/core/transport/http/middleware"
	core_http_server "github.com/bitBillet/todo-go/internal/core/transport/http/server"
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

	logger.Debug("Starting todo app")

	usersTransportHttp := users_transport_http.NewUsersHttpHandler(nil)
	usersRoutes := usersTransportHttp.Routes()

	apiVersionRouter := core_http_server.NewApiVersionRouter(core_http_server.ApiVersion1)
	apiVersionRouter.RegisterRoutes(usersRoutes...)

	httpServer := core_http_server.NewHttpServer(
		core_http_server.NewConfigMust(),
		logger,
		core_http_middleware.RequestId(),
		core_http_middleware.Logger(logger),
		core_http_middleware.Panic(),
		core_http_middleware.Trace(),
	)
	httpServer.RegisterApiRouters(apiVersionRouter)

	if err := httpServer.Run(ctx); err != nil {
		logger.Error("Http server run error", zap.Error(err))
	}
}
