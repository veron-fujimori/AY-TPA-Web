package config

import (
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	pbChat "github.com/Acad600-TPA/WEB-VM-242/api-gateway/proto/chat"
	pbCommunity "github.com/Acad600-TPA/WEB-VM-242/api-gateway/proto/community"
	pbThread "github.com/Acad600-TPA/WEB-VM-242/api-gateway/proto/thread"
	pbUser "github.com/Acad600-TPA/WEB-VM-242/api-gateway/proto/user"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Config struct {
	ServerPort               string
	JwtSecret                string
	GoogleClientID           string
	GoogleClientSecret       string
	GoogleRedirectURL        string
	FrontendOrigin           string
	FrontendOAuthCallbackURL string
	UserServiceTarget        string
	ThreadServiceTarget      string
	ChatServiceTarget        string
	CommunityServiceTarget   string
}

var (
	AppConfig *Config = &Config{}

	ThreadServiceClient    pbThread.ThreadServiceClient
	UserServiceClient      pbUser.UserServiceClient
	ChatServiceClient      pbChat.ChatServiceClient
	CommunityServiceClient pbCommunity.CommunityServiceClient

	threadConn    *grpc.ClientConn
	userConn      *grpc.ClientConn
	chatConn      *grpc.ClientConn
	communityConn *grpc.ClientConn

	JwtSecret                string
	GoogleClientID           string
	GoogleClientSecret       string
	GoogleRedirectURL        string
	FrontendOrigin           string
	FrontendOAuthCallbackURL string

	closeMu sync.Mutex
)

func GetConfig() *Config {
	return AppConfig
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	if fallback != "" {
		log.Printf("INFO: Environment variable %s not set or empty, using default.", key)
	} else {
		log.Printf("Warning: Environment variable %s not set or empty, and no default provided.", key)
	}
	return fallback
}

func getEnvOrFatal(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("FATAL: Required environment variable %s is not set or is empty.", key)
	}
	return value
}

func LoadAllConfigs() {
	log.Println("API Gateway - Loading configurations...")

	JwtSecret = getEnvOrFatal("JWT_SECRET")
	GoogleClientID = getEnv("GOOGLE_CLIENT_ID", "")
	GoogleClientSecret = getEnv("GOOGLE_CLIENT_SECRET", "")
	GoogleRedirectURL = getEnv("GOOGLE_REDIRECT_URL", "http://localhost:8000/google/callback")
	FrontendOrigin = getEnv("FRONTEND_ORIGIN", "http://localhost:80")
	FrontendOAuthCallbackURL = getEnv("FRONTEND_OAUTH_CALLBACK_URL", FrontendOrigin+"/login")

	if GoogleClientID == "" || GoogleClientSecret == "" {
		log.Println("Warning: GOOGLE_CLIENT_ID or GOOGLE_CLIENT_SECRET not set. Google Login may fail.")
	}
	log.Println("API Gateway - Configurations loaded.")
}

func SetupGrpcClients() error {
	var err error
	log.Println("API Gateway - Setting up gRPC client connections...")

	userServiceTarget := getEnvOrFatal("USER_SERVICE_TARGET")
	userConn, err = grpc.Dial(
		userServiceTarget,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
		grpc.WithTimeout(30*time.Second),
	)
	if err != nil {
		log.Printf("ERROR: Did not connect to User Service at %s: %v", userServiceTarget, err)
		return fmt.Errorf("koneksi ke User Service gagal: %w", err)
	}
	UserServiceClient = pbUser.NewUserServiceClient(userConn)
	log.Println("API Gateway - Successfully connected to User Service.")

	threadServiceTarget := getEnvOrFatal("THREAD_SERVICE_TARGET")
	log.Printf("Attempting to connect to Thread Service at: %s", threadServiceTarget)
	threadConn, err = grpc.Dial(
		threadServiceTarget,

		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
		grpc.WithTimeout(30*time.Second),
	)
	if err != nil {
		log.Printf("ERROR: Did not connect to Thread Service at %s: %v", threadServiceTarget, err)

		if userConn != nil {
			userConn.Close()
		}
		return fmt.Errorf("koneksi ke Thread Service gagal: %w", err)
	}
	ThreadServiceClient = pbThread.NewThreadServiceClient(threadConn)
	log.Println("API Gateway - Successfully connected to Thread Service.")

	chatServiceTarget := getEnvOrFatal("CHAT_SERVICE_TARGET")
	log.Printf("Attempting to connect to Chat Service at: %s", chatServiceTarget)
	chatConn, err = grpc.Dial(
		chatServiceTarget,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
		grpc.WithTimeout(30*time.Second),
	)
	if err != nil {
		log.Printf("ERROR: Did not connect to Chat Service at %s: %v", chatServiceTarget, err)

		if userConn != nil {
			userConn.Close()
		}
		if threadConn != nil {
			threadConn.Close()
		}
		return fmt.Errorf("koneksi ke Chat Service gagal: %w", err)
	}
	ChatServiceClient = pbChat.NewChatServiceClient(chatConn)
	log.Println("API Gateway - Successfully connected to Chat Service.")

	communityServiceTarget := getEnvOrFatal("COMMUNITY_SERVICE_TARGET")
	log.Printf("Attempting to connect to Community Service at: %s", communityServiceTarget)
	communityConn, err = grpc.Dial(
		communityServiceTarget,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
		grpc.WithTimeout(30*time.Second),
	)
	if err != nil {
		log.Printf("ERROR: Did not connect to Community Service at %s: %v", communityServiceTarget, err)

		if userConn != nil {
			userConn.Close()
		}
		if threadConn != nil {
			threadConn.Close()
		}
		if chatConn != nil {
			chatConn.Close()
		}
		return fmt.Errorf("koneksi ke Community Service gagal: %w", err)
	}
	CommunityServiceClient = pbCommunity.NewCommunityServiceClient(communityConn)
	log.Println("API Gateway - Successfully connected to Community Service.")
	return nil
}

func CloseConnections() {
	closeMu.Lock()
	defer closeMu.Unlock()
	log.Println("API Gateway - Closing gRPC connections...")
	closedCount := 0
	if userConn != nil {
		if err := userConn.Close(); err != nil {
			log.Printf("Error closing User Service connection: %v", err)
		} else {
			log.Println("User Service connection closed.")
			closedCount++
		}
		userConn = nil
	}
	if threadConn != nil {
		if err := threadConn.Close(); err != nil {
			log.Printf("Error closing Thread Service connection: %v", err)
		} else {
			log.Println("Thread Service connection closed.")
			closedCount++
		}
		threadConn = nil
	}
	if chatConn != nil {
		if err := chatConn.Close(); err != nil {
			log.Printf("Error closing Chat Service connection: %v", err)
		} else {
			log.Println("Chat Service connection closed.")
			closedCount++
		}
		chatConn = nil
	}
	if communityConn != nil {
		if err := communityConn.Close(); err != nil {
			log.Printf("Error closing Community Service connection: %v", err)
		} else {
			log.Println("Community Service connection closed.")
			closedCount++
		}
		communityConn = nil
	}
	log.Printf("API Gateway - Closed %d gRPC connections.", closedCount)
}
