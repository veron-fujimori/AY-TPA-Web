package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/config"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/handler"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/routes"
	"github.com/sirupsen/logrus"
)

// @title YOO BRO
// @version 1.0
// @host localhost:8000
// @BasePath /
// @schemes http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
func main() {
	config.InitLogger()
	logger := config.GetLogger()

	config.LogInfo("api_gateway_startup_initiated", logrus.Fields{
		"service":   "api-gateway",
		"version":   "1.0",
		"component": "main",
		"operation": "startup",
	})

	config.LogInfo("loading_application_configurations", logrus.Fields{
		"component": "main",
		"operation": "config_load",
	})
	config.LoadAllConfigs()
	config.LogInfo("application_configurations_loaded_successfully", logrus.Fields{
		"component": "main",
		"operation": "config_load",
	})

	config.LogInfo("setting_up_grpc_client_connections", logrus.Fields{
		"component": "main",
		"operation": "grpc_setup",
	})
	err := config.SetupGrpcClients()
	if err != nil {
		config.LogError(err, logrus.Fields{
			"component": "main",
			"operation": "grpc_setup",
		}, "failed_to_setup_grpc_clients")
		return
	}
	defer func() {
		config.LogInfo("closing_grpc_connections", logrus.Fields{
			"component": "main",
			"operation": "cleanup",
		})
		config.CloseConnections()
	}()
	config.LogInfo("grpc_client_connections_established_successfully", logrus.Fields{
		"component": "main",
		"operation": "grpc_setup",
	})

	config.LogInfo("initializing_application_handlers", logrus.Fields{
		"component": "main",
		"operation": "handler_init",
	})
	handler.SetupGoogleOauth()
	handler.InitChatService()
	handler.InitCommunityService()
	config.LogInfo("application_handlers_initialized_successfully", logrus.Fields{
		"component": "main",
		"operation": "handler_init",
	})

	config.LogInfo("setting_up_http_router", logrus.Fields{
		"component": "main",
		"operation": "router_setup",
	})
	router := routes.SetupRouter()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
		config.LogInfo("using_default_port", logrus.Fields{
			"component":    "main",
			"operation":    "server_config",
			"default_port": port,
			"reason":       "PORT_env_var_not_set",
		})
	}

	addr := fmt.Sprintf(":%s", port)

	config.LogInfo("starting_http_server", logrus.Fields{
		"component": "main",
		"operation": "server_start",
		"port":      port,
		"address":   addr,
	})

	server := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	err = server.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		config.LogError(err, logrus.Fields{
			"component": "main",
			"operation": "server_start",
			"port":      port,
			"address":   addr,
		}, "failed_to_start_http_server")
		logger.Fatal("Server startup failed")
	}

	config.LogInfo("api_gateway_shutdown_completed", logrus.Fields{
		"component": "main",
		"operation": "shutdown",
	})
}
