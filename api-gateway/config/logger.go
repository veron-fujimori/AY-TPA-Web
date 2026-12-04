package config

import (
	"os"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
)

var Logger *logrus.Logger

func InitLogger() {
	Logger = logrus.New()
	env := strings.ToLower(os.Getenv("APP_ENV"))
	if env == "" {
		env = "development"
	}
	logLevel := strings.ToUpper(os.Getenv("LOG_LEVEL"))

	switch env {
	case "production", "prod":
		Logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: "2006-01-02 15:04:05",
		})
		if logLevel == "" {
			logLevel = "INFO"
		}

	case "staging", "stage":
		Logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: "2006-01-02 15:04:05",
		})
		if logLevel == "" {
			logLevel = "DEBUG"
		}

	default: // development, dev, or any other valu
		// Development: Text format with colors, DEBUG leve
		Logger.SetFormatter(&logrus.TextFormatter{
			ForceColors:     true,
			FullTimestamp:   true,
			TimestampFormat: "2006-01-02 15:04:05",
		})
		if logLevel == "" {
			logLevel = "DEBUG"
		}
	}

	// Set log leve
	level, err := logrus.ParseLevel(logLevel)
	if err != nil {
		Logger.Warn("Invalid log level, defaulting to INFO")
		level = logrus.InfoLevel
	}
	Logger.SetLevel(level)

	// Set output to stdou
	Logger.SetOutput(os.Stdout)

	// Log initializatio
	Logger.WithFields(logrus.Fields{
		"environment": env,
		"log_level":   level.String(),
		"service":     "api-gateway",
	}).Info("Logger initialized successfully")
}

// GetLogger returns the configured logger instanc
func GetLogger() *logrus.Logger {
	if Logger == nil {
		InitLogger()
	}
	return Logger
}

// Helper functions for easy loggin
func LogDebug(message string, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	Logger.WithFields(fields).Debug(message)
}

func LogInfo(message string, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	Logger.WithFields(fields).Info(message)
}

func LogWarn(message string, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	Logger.WithFields(fields).Warn(message)
}

func LogErrorMsg(message string, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	Logger.WithFields(fields).Error(message)
}

func LogFatal(message string, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	Logger.WithFields(fields).Fatal(message)
}

// Helper functions for structured loggin
func LogWithFields(level logrus.Level, fields logrus.Fields, message string) {
	Logger.WithFields(fields).Log(level, message)
}

func LogError(err error, fields logrus.Fields, message string) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	fields["error"] = err.Error()
	Logger.WithFields(fields).Error(message)
}

func LogRequest(method, path, userID string, statusCode int, duration string) {
	Logger.WithFields(logrus.Fields{
		"method":      method,
		"path":        path,
		"user_id":     userID,
		"status_code": statusCode,
		"duration":    duration,
	}).Info("HTTP Request processed")
}

// LogPerformance logs performance-related metric
func LogPerformance(operation string, duration time.Duration, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	fields["operation"] = operation
	fields["duration_ms"] = duration.Milliseconds()
	fields["duration"] = duration.String()
	fields["type"] = "performance"

	// Log as warning if operation takes too long (> 1 second
	if duration > time.Second {
		Logger.WithFields(fields).Warn("slow_operation_detected")
	} else {
		Logger.WithFields(fields).Debug("operation_performance_logged")
	}
}

// LogGRPCCall logs gRPC service call
func LogGRPCCall(service, method string, duration time.Duration, err error, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	fields["component"] = "grpc_client"
	fields["service"] = service
	fields["method"] = method
	fields["duration_ms"] = duration.Milliseconds()

	if err != nil {
		fields["error"] = err.Error()
		Logger.WithFields(fields).Error("grpc_call_failed")
	} else {
		Logger.WithFields(fields).Debug("grpc_call_completed")
	}
}

// LogSecurity logs security-related event
func LogSecurity(event string, level string, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	fields["component"] = "security"
	fields["event"] = event
	fields["type"] = "security"

	switch level {
	case "critical":
		Logger.WithFields(fields).Error("security_event_critical")
	case "warning":
		Logger.WithFields(fields).Warn("security_event_warning")
	case "info":
		Logger.WithFields(fields).Info("security_event_info")
	default:
		Logger.WithFields(fields).Info("security_event")
	}
}

// LogStartup logs application startup event
func LogStartup(component string, status string, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	fields["component"] = component
	fields["status"] = status
	fields["type"] = "startup"

	if status == "success" {
		Logger.WithFields(fields).Info("component_startup_successful")
	} else {
		Logger.WithFields(fields).Error("component_startup_failed")
	}
}

// LogBusinessLogic logs business logic event
func LogBusinessLogic(operation string, entityType string, entityID string, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	fields["component"] = "business_logic"
	fields["operation"] = operation
	fields["entity_type"] = entityType
	fields["entity_id"] = entityID
	fields["type"] = "business"

	Logger.WithFields(fields).Info("business_operation_executed")
}

// LogExternalService logs external service interaction
func LogExternalService(service string, operation string, statusCode int, duration time.Duration, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	fields["component"] = "external_service"
	fields["service"] = service
	fields["operation"] = operation
	fields["status_code"] = statusCode
	fields["duration_ms"] = duration.Milliseconds()
	fields["type"] = "external"

	if statusCode >= 500 {
		Logger.WithFields(fields).Error("external_service_server_error")
	} else if statusCode >= 400 {
		Logger.WithFields(fields).Warn("external_service_client_error")
	} else {
		Logger.WithFields(fields).Info("external_service_success")
	}
}

// LogValidationError logs validation errors with detailed informatio
func LogValidationError(field string, value interface{}, rule string, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	fields["component"] = "validation"
	fields["field"] = field
	fields["value"] = value
	fields["rule"] = rule
	fields["type"] = "validation_error"

	Logger.WithFields(fields).Warn("validation_failed")
}
