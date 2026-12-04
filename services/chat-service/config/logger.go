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
			TimestampFormat: time.RFC3339,
			FieldMap: logrus.FieldMap{
				logrus.FieldKeyTime:  "timestamp",
				logrus.FieldKeyLevel: "level",
				logrus.FieldKeyMsg:   "message",
			},
		})
		if logLevel == "" {
			logLevel = "INFO"
		}

	case "staging", "stage":

		Logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339,
			PrettyPrint:     false,
			FieldMap: logrus.FieldMap{
				logrus.FieldKeyTime:  "timestamp",
				logrus.FieldKeyLevel: "level",
				logrus.FieldKeyMsg:   "message",
				logrus.FieldKeyFunc:  "function",
				logrus.FieldKeyFile:  "file",
			},
		})
		if logLevel == "" {
			logLevel = "DEBUG"
		}

	default:

		Logger.SetFormatter(&logrus.TextFormatter{
			ForceColors:     true,
			FullTimestamp:   true,
			TimestampFormat: "2006-01-02 15:04:05",
			DisableQuote:    true,
		})
		if logLevel == "" {
			logLevel = "DEBUG"
		}
	}

	level, err := logrus.ParseLevel(logLevel)
	if err != nil {
		Logger.SetLevel(logrus.InfoLevel)
		Logger.WithError(err).Warn("invalid_log_level_using_default")
	} else {
		Logger.SetLevel(level)
	}

	Logger.SetOutput(os.Stdout)

	Logger.WithFields(logrus.Fields{
		"service":     "chat-service",
		"environment": env,
		"log_level":   level.String(),
		"component":   "logger",
	}).Info("logger_initialized_successfully")
}

func GetLogger() *logrus.Logger {
	if Logger == nil {
		InitLogger()
	}
	return Logger
}

func LogDebug(message string, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	fields["service"] = "chat-service"
	Logger.WithFields(fields).Debug(message)
}

func LogInfo(message string, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	fields["service"] = "chat-service"
	Logger.WithFields(fields).Info(message)
}

func LogWarn(message string, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	fields["service"] = "chat-service"
	Logger.WithFields(fields).Warn(message)
}

func LogErrorMsg(message string, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	fields["service"] = "chat-service"
	Logger.WithFields(fields).Error(message)
}

func LogFatal(message string, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	fields["service"] = "chat-service"
	Logger.WithFields(fields).Fatal(message)
}

func LogWithFields(level logrus.Level, fields logrus.Fields, message string) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	fields["service"] = "chat-service"
	Logger.WithFields(fields).Log(level, message)
}

func LogError(err error, fields logrus.Fields, message string) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	fields["service"] = "chat-service"
	fields["error"] = err.Error()
	Logger.WithFields(fields).Error(message)
}

func LogGRPCRequest(method string, userID string, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	fields["service"] = "chat-service"
	fields["component"] = "grpc_server"
	fields["method"] = method
	fields["user_id"] = userID
	fields["type"] = "grpc_request"

	Logger.WithFields(fields).Info("grpc_request_received")
}

func LogGRPCResponse(method string, duration time.Duration, err error, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	fields["service"] = "chat-service"
	fields["component"] = "grpc_server"
	fields["method"] = method
	fields["duration_ms"] = duration.Milliseconds()
	fields["type"] = "grpc_response"

	if err != nil {
		fields["error"] = err.Error()
		Logger.WithFields(fields).Error("grpc_request_failed")
	} else {
		Logger.WithFields(fields).Info("grpc_request_completed")
	}
}

func LogDatabaseOperation(operation string, table string, duration time.Duration, err error, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	fields["service"] = "chat-service"
	fields["component"] = "database"
	fields["operation"] = operation
	fields["table"] = table
	fields["duration_ms"] = duration.Milliseconds()
	fields["type"] = "database"

	if err != nil {
		fields["error"] = err.Error()
		Logger.WithFields(fields).Error("database_operation_failed")
	} else {
		Logger.WithFields(fields).Debug("database_operation_completed")
	}
}

func LogBusinessLogic(operation string, entityType string, entityID string, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	fields["service"] = "chat-service"
	fields["component"] = "business_logic"
	fields["operation"] = operation
	fields["entity_type"] = entityType
	fields["entity_id"] = entityID
	fields["type"] = "business"

	Logger.WithFields(fields).Info("business_operation_executed")
}

func LogSecurity(event string, level string, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	fields["service"] = "chat-service"
	fields["component"] = "security"
	fields["event"] = event
	fields["type"] = "security"

	switch level {
	case "critical":
		Logger.WithFields(fields).Error("security_event_critical")
	case "warning":
		Logger.WithFields(fields).Warn("security_event_warning")
	default:
		Logger.WithFields(fields).Info("security_event_info")
	}
}

func LogStartup(component string, status string, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	fields["service"] = "chat-service"
	fields["component"] = component
	fields["status"] = status
	fields["type"] = "startup"

	if status == "success" {
		Logger.WithFields(fields).Info("component_started_successfully")
	} else {
		Logger.WithFields(fields).Error("component_startup_failed")
	}
}

func LogValidationError(field string, value interface{}, rule string, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	fields["service"] = "chat-service"
	fields["component"] = "validation"
	fields["field"] = field
	fields["value"] = value
	fields["rule"] = rule
	fields["type"] = "validation_error"

	Logger.WithFields(fields).Warn("validation_failed")
}

func LogChatOperation(operation string, chatID string, userID string, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	fields["service"] = "chat-service"
	fields["component"] = "chat_operations"
	fields["operation"] = operation
	fields["chat_id"] = chatID
	fields["user_id"] = userID
	fields["type"] = "chat_operation"

	Logger.WithFields(fields).Info("chat_operation_executed")
}

func LogMessageOperation(operation string, messageID string, senderID string, recipientID string, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	fields["service"] = "chat-service"
	fields["component"] = "message_operations"
	fields["operation"] = operation
	fields["message_id"] = messageID
	fields["sender_id"] = senderID
	fields["recipient_id"] = recipientID
	fields["type"] = "message_operation"

	Logger.WithFields(fields).Info("message_operation_executed")
}

func LogWebSocketOperation(operation string, connectionID string, userID string, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	fields["service"] = "chat-service"
	fields["component"] = "websocket_operations"
	fields["operation"] = operation
	fields["connection_id"] = connectionID
	fields["user_id"] = userID
	fields["type"] = "websocket_operation"

	Logger.WithFields(fields).Info("websocket_operation_executed")
}
