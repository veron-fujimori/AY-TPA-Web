package handler

import (
	"log"
	"net/http"

	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/config"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/lib/utils"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/models"
	pbCommunity "github.com/Acad600-TPA/WEB-VM-242/api-gateway/proto/community"
)

func GetCategoriesHandler(w http.ResponseWriter, r *http.Request) {
	userID := utils.GetUserIDFromContext(r.Context())

	log.Printf("GetCategoriesHandler: Request received (UserID: %s)", userID)

	if config.CommunityServiceClient == nil {
		log.Println("ERROR: GetCategoriesHandler - CommunityServiceClient is nil")
		utils.SendErrorResponse(w, http.StatusInternalServerError, "Layanan kategori tidak tersedia.")
		return
	}

	ctx, cancel := utils.WithTimeout(utils.DefaultTimeout)
	defer cancel()

	grpcReq := &pbCommunity.ListCommunityCategoriesRequest{}

	log.Println("GetCategoriesHandler: Calling CommunityService.ListCommunityCategories...")
	grpcResp, err := config.CommunityServiceClient.ListCommunityCategories(ctx, grpcReq)
	if utils.HandleGrpcError(w, err, "Gagal mengambil data kategori") {
		return
	}

	apiCategories := make([]models.CategoryApiResponse, 0, len(grpcResp.GetCategories()))
	for _, catProto := range grpcResp.GetCategories() {
		apiCategories = append(apiCategories, models.CategoryApiResponse{
			ID:             catProto.GetId(),
			Name:           catProto.GetName(),
			Description:    catProto.GetDescription(),
			CommunityCount: int64(catProto.GetCommunityCount()),
		})
	}
	log.Printf("GetCategoriesHandler: Returning %d categories.", len(apiCategories))
	utils.SendSuccessResponse(w, http.StatusOK, apiCategories)
}
