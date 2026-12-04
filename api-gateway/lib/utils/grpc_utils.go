package utils

import (
	"fmt"
	"log"
	"net/http"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func HandleGrpcError(w http.ResponseWriter, err error, defaultPublicMessage string) bool {
	if err == nil {
		return false
	}

	st, ok := status.FromError(err)
	if !ok {
		log.Printf("ERROR: Non-gRPC error encountered during service call: %v", err)
		SendErrorResponse(w, http.StatusInternalServerError, "Gagal berkomunikasi dengan layanan internal.")
		return true
	}

	httpStatusCode := GrpcStatusToHttp(st.Code())
	publicMessage := st.Message()
	if publicMessage == "" {
		publicMessage = defaultPublicMessage
		if publicMessage == "" {
			publicMessage = fmt.Sprintf("Terjadi kesalahan layanan (Kode Internal: %s)", st.Code().String())
		}
	}
	log.Printf("ERROR: gRPC call failed: Code=[%s], Message=[%s] (Mapped to HTTP %d)", st.Code(), st.Message(), httpStatusCode)
	SendErrorResponse(w, httpStatusCode, publicMessage)
	return true
}

func GrpcStatusToHttp(code codes.Code) int {
	switch code {
	case codes.OK:
		return http.StatusOK
	case codes.Canceled:
		return 499
	case codes.Unknown:
		return http.StatusInternalServerError
	case codes.InvalidArgument:
		return http.StatusBadRequest
	case codes.DeadlineExceeded:
		return http.StatusGatewayTimeout
	case codes.NotFound:
		return http.StatusNotFound
	case codes.AlreadyExists:
		return http.StatusConflict
	case codes.PermissionDenied:
		return http.StatusForbidden
	case codes.ResourceExhausted:
		return http.StatusTooManyRequests
	case codes.FailedPrecondition:
		return http.StatusBadRequest
	case codes.Aborted:
		return http.StatusConflict
	case codes.OutOfRange:
		return http.StatusBadRequest
	case codes.Unimplemented:
		return http.StatusNotImplemented
	case codes.Internal:
		return http.StatusInternalServerError
	case codes.Unavailable:
		return http.StatusServiceUnavailable
	case codes.DataLoss:
		return http.StatusInternalServerError
	case codes.Unauthenticated:
		return http.StatusUnauthorized
	default:
		log.Printf("Warning: Unknown gRPC status code encountered: %s - Mapping to 500", code)
		return http.StatusInternalServerError
	}
}
