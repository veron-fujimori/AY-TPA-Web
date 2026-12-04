package handler

import (
	"log"
	"net/http"

	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/config"
	utils "github.com/Acad600-TPA/WEB-VM-242/api-gateway/lib/utils"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/models"
	pbUser "github.com/Acad600-TPA/WEB-VM-242/api-gateway/proto/user"
	"google.golang.org/grpc/metadata"
)

func RequestPremiumVerificationHandler(w http.ResponseWriter, r *http.Request) {
	handlerName := "RequestPremiumVerificationHandler"
	userID := utils.GetUserIDFromContext(r.Context())
	if userID == "" {
		log.Printf("ERROR [%s]: UserID missing from context", handlerName)
		utils.SendErrorResponse(w, http.StatusUnauthorized, "Sesi tidak valid atau token tidak ditemukan.")
		return
	}

	var requestBody models.PremiumVerificationRequest
	if !utils.HandleRequestBody(w, r, &requestBody) {

		return
	}

	log.Printf("[%s] User %s is requesting premium verification.", handlerName, userID)

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	md := metadata.New(map[string]string{"user_id": userID})
	ctxWithMetadata := metadata.NewOutgoingContext(ctx, md)

	grpcReq := &pbUser.RequestPremiumVerificationRequest{
		NationalIdentityNumber: requestBody.NationalIdentityNumber,
		Reason:                 requestBody.Reason,
		FacePictureUrl:         requestBody.FacePictureURL,
	}

	grpcResp, err := config.UserServiceClient.RequestPremiumVerification(ctxWithMetadata, grpcReq)
	if err != nil {
		log.Printf("ERROR [%s]: gRPC call to UserServiceClient.RequestPremiumVerification failed for UserID %s: %v", handlerName, userID, err)

		utils.SendErrorResponse(w, http.StatusInternalServerError, "Gagal mengirim permintaan verifikasi. Coba lagi nanti.")
		return
	}

	if !grpcResp.GetSuccess() {

		utils.SendSuccessResponse(w, http.StatusOK, models.PremiumVerificationResponse{
			Message: grpcResp.GetMessage(),
			Success: false,
		})
		return
	}

	utils.SendSuccessResponse(w, http.StatusCreated, models.PremiumVerificationResponse{
		RequestID: grpcResp.GetRequestId(),
		Message:   grpcResp.GetMessage(),
		Success:   true,
	})
}
