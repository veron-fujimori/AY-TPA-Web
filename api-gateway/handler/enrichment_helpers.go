package handler

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/config"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/lib/utils"
	"github.com/Acad600-TPA/WEB-VM-242/api-gateway/models"
	pbCommunity "github.com/Acad600-TPA/WEB-VM-242/api-gateway/proto/community"
	pbThread "github.com/Acad600-TPA/WEB-VM-242/api-gateway/proto/thread"
	pbUser "github.com/Acad600-TPA/WEB-VM-242/api-gateway/proto/user"

	"google.golang.org/grpc/status"
)

func FetchUserBatchData(ctx context.Context, userIDs []string) (map[string]models.ThreadAuthorInfo, error) {
	helperName := "FetchUserBatchData"
	userDataMap := make(map[string]models.ThreadAuthorInfo)
	if len(userIDs) == 0 {
		return userDataMap, nil
	}

	if config.UserServiceClient == nil {
		log.Printf("ERROR [%s]: User service client is not initialized", helperName)
		return nil, fmt.Errorf("user service client is not available")
	}

	log.Printf("[%s] Fetching user details for %d IDs", helperName, len(userIDs))

	grpcReq := &pbUser.GetUsersBatchRequest{UserIds: userIDs}

	fetchCtx, cancel := utils.WithTimeoutFromContext(ctx, 5*time.Second)
	defer cancel()

	log.Printf("[%s] Calling UserServiceClient.GetUsersBatch for %d IDs", helperName, len(userIDs))
	grpcResp, err := config.UserServiceClient.GetUsersBatch(fetchCtx, grpcReq)
	if err != nil {
		st, _ := status.FromError(err)
		log.Printf("ERROR [%s]: UserServiceClient.GetUsersBatch failed: %v (Code: %s)", helperName, err, st.Code())
		return nil, fmt.Errorf("failed to fetch user details: %w", err)
	}

	log.Printf("[%s] Received response from UserServiceClient.GetUsersBatch", helperName)
	if grpcResp == nil {
		log.Printf("ERROR [%s]: Received nil response from UserServiceClient.GetUsersBatch", helperName)
		return nil, fmt.Errorf("received nil response from user service")
	}

	users := grpcResp.GetUsers()
	if users == nil {
		log.Printf("ERROR [%s]: Users list in response is nil", helperName)
		return userDataMap, nil
	}

	log.Printf("[%s] Processing %d users from response", helperName, len(users))
	for _, userInfo := range users {
		if userInfo != nil {
			userDataMap[userInfo.GetId()] = models.ThreadAuthorInfo{
				ID:             userInfo.GetId(),
				Username:       userInfo.GetUsername(),
				Name:           userInfo.GetName(),
				ProfilePicture: userInfo.GetProfilePicture(),
				IsVerified:     userInfo.GetIsVerified(),
				FollowerCount:  userInfo.GetFollowerCount(),
			}
			log.Printf("[%s] Mapped user: %s (%s)", helperName, userInfo.GetName(), userInfo.GetId())
		} else {
			log.Printf("[%s] Skipping nil user info in response", helperName)
		}
	}
	log.Printf("[%s] Successfully fetched details for %d users", helperName, len(userDataMap))
	return userDataMap, nil
}

func FetchFollowingIDs(ctx context.Context, userID string) ([]string, error) {
	helperName := "FetchFollowingIDs"
	if userID == "" {
		return []string{}, nil
	}
	if config.UserServiceClient == nil {
		return nil, fmt.Errorf("user service client is not available")
	}

	grpcReq := &pbUser.UserRequest{UserId: userID}
	fetchCtx, cancel := utils.WithTimeoutFromContext(ctx, 3*time.Second)
	defer cancel()

	log.Printf("[%s] Calling UserServiceClient.GetFollowingList for UserID: %s", helperName, userID)
	grpcResp, err := config.UserServiceClient.GetFollowingList(fetchCtx, grpcReq)
	if err != nil {
		st, _ := status.FromError(err)
		log.Printf("ERROR [%s]: UserServiceClient.GetFollowingList failed for %s: %v (Code: %s)", helperName, userID, err, st.Code())
		return nil, fmt.Errorf("failed to fetch following list: %w", err)
	}
	ids := grpcResp.GetUserIds()
	log.Printf("[%s] Found %d following IDs for user %s", helperName, len(ids), userID)
	return ids, nil
}

func EnrichThreadsWithDetails(ctx context.Context, threadsProto []*pbThread.ThreadProto) ([]models.ThreadFeedItemApiResponse, error) {
	return EnrichThreadsWithDetailsAndBlockFilter(ctx, threadsProto, "")
}

func EnrichThreadsWithDetailsAndBlockFilter(ctx context.Context, threadsProto []*pbThread.ThreadProto, requesterUserID string) ([]models.ThreadFeedItemApiResponse, error) {
	helperName := "EnrichThreadsWithDetailsAndBlockFilter"
	if len(threadsProto) == 0 {
		return []models.ThreadFeedItemApiResponse{}, nil
	}
	log.Printf("[%s] Starting enrichment for %d threads (requester: %s)...", helperName, len(threadsProto), requesterUserID)

	filteredThreads := threadsProto
	if requesterUserID != "" {
		blockedUserIDs, err := FetchBlockedUserIDs(ctx, requesterUserID)
		if err != nil {
			log.Printf("[%s] Failed to fetch blocked users, continuing without filtering: %v", helperName, err)
		} else {
			filteredThreads = FilterThreadsByBlockedUsers(threadsProto, blockedUserIDs)
		}
	}

	if len(filteredThreads) == 0 {
		log.Printf("[%s] No threads remaining after block filtering", helperName)
		return []models.ThreadFeedItemApiResponse{}, nil
	}
	log.Printf("[%s] Processing %d threads after block filtering...", helperName, len(filteredThreads))
	authorIDs := make(map[string]bool)
	communityIDs := make(map[string]bool)
	reposterIDs := make(map[string]bool)
	originalThreadAuthorIDs := make(map[string]bool)

	for _, t := range filteredThreads {
		if t.UserId != "" {
			authorIDs[t.UserId] = true
		}
		if t.CommunityId != "" {
			communityIDs[t.CommunityId] = true
		}
		if t.ReposterId != "" {
			reposterIDs[t.ReposterId] = true
		}
		if t.OriginalThread != nil && t.OriginalThread.UserId != "" {
			originalThreadAuthorIDs[t.OriginalThread.UserId] = true
		}
	}

	allUserIDsToFetch := make(map[string]bool)
	for id := range authorIDs {
		allUserIDsToFetch[id] = true
	}
	for id := range reposterIDs {
		allUserIDsToFetch[id] = true
	}
	for id := range originalThreadAuthorIDs {
		allUserIDsToFetch[id] = true
	}

	authorIDList := []string{}
	for id := range allUserIDsToFetch {
		authorIDList = append(authorIDList, id)
	}

	communityIDList := []string{}
	for id := range communityIDs {
		communityIDList = append(communityIDList, id)
	}

	var wg sync.WaitGroup
	var userDataMap map[string]models.ThreadAuthorInfo
	var communityDataMap map[string]models.ThreadCommunityInfo
	errChan := make(chan error, 2)

	if len(authorIDList) > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			data, err := FetchUserBatchData(ctx, authorIDList)
			if err != nil {
				errChan <- fmt.Errorf("user enrichment failed: %w", err)
				return
			}
			userDataMap = data
		}()
	} else {
		userDataMap = make(map[string]models.ThreadAuthorInfo)
	}

	if len(communityIDList) > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			data, err := FetchCommunityBatchData(ctx, communityIDList)
			if err != nil {
				errChan <- fmt.Errorf("community enrichment failed: %w", err)
				return
			}
			communityDataMap = data
		}()
	} else {
		communityDataMap = make(map[string]models.ThreadCommunityInfo)
	}

	go func() { wg.Wait(); close(errChan) }()

	var firstError error
	for err := range errChan {
		if firstError == nil {
			firstError = err
		}
	}
	if firstError != nil {
		log.Printf("ERROR [%s]: Enrichment failed: %v", helperName, firstError)
		return nil, firstError
	}
	apiThreads := make([]models.ThreadFeedItemApiResponse, 0, len(filteredThreads))
	for _, tProto := range filteredThreads {

		authorInfo, ok := userDataMap[tProto.UserId]
		if !ok {
			authorInfo = models.ThreadAuthorInfo{
				ID:             tProto.UserId,
				Name:           "Unknown User",
				Username:       "unknown",
				ProfilePicture: "/default-avatar.png",
				IsVerified:     false,
			}
		}

		var reposterInfo *models.ThreadAuthorInfo
		if tProto.ReposterId != "" {
			if info, okR := userDataMap[tProto.ReposterId]; okR {
				reposterInfo = &info
			} else {
				reposterInfo = &models.ThreadAuthorInfo{
					ID:             tProto.ReposterId,
					Name:           "Unknown User",
					Username:       "unknown",
					ProfilePicture: "/default-avatar.png",
					IsVerified:     false,
				}
			}
		}

		var communityInfo *models.ThreadCommunityInfo
		if tProto.CommunityId != "" {
			if info, okC := communityDataMap[tProto.CommunityId]; okC {
				communityInfo = &info
			} else {
				communityInfo = &models.ThreadCommunityInfo{
					ID:   tProto.CommunityId,
					Name: "Unknown Community",
				}
			}
		}

		apiCategories := make([]models.ThreadCategoryInfo, 0)
		for _, c := range tProto.Categories {
			apiCategories = append(apiCategories, models.ThreadCategoryInfo{
				ID:   c.Id,
				Name: c.Name,
			})
		}

		var pollInfo *models.ThreadPollInfo
		if tProto.Poll != nil {
			pollOptionsAPI := make([]models.ThreadPollOptionResult, 0)
			userVoteIdx := tProto.Poll.UserVoteIndex

			for i, optText := range tProto.Poll.Options {
				votes := int64(0)
				if count, ok := tProto.Poll.Results[int32(i)]; ok {
					votes = count
				}
				isVoted := (userVoteIdx == int32(i))
				pollOptionsAPI = append(pollOptionsAPI, models.ThreadPollOptionResult{
					Option:        optText,
					Votes:         votes,
					IsVotedByUser: isVoted,
				})
			}

			idxPtr := new(int)
			*idxPtr = int(userVoteIdx)
			if userVoteIdx == -1 {
				idxPtr = nil
			}

			pollInfo = &models.ThreadPollInfo{
				ID:                   tProto.Poll.Id,
				Question:             tProto.Poll.Question,
				Options:              pollOptionsAPI,
				Status:               tProto.Poll.Status.String(),
				ExpiresAt:            tProto.Poll.ExpiresAt.AsTime(),
				TotalVotes:           tProto.Poll.TotalVotes,
				UserVotedOptionIndex: idxPtr,
			}
		}

		var originalThreadMapped *models.ThreadFeedItemApiResponse
		if tProto.OriginalThread != nil {
			originalAuthorInfo, okOA := userDataMap[tProto.OriginalThread.UserId]
			if !okOA {
				originalAuthorInfo = models.ThreadAuthorInfo{
					ID:             tProto.OriginalThread.UserId,
					Name:           "Unknown User",
					Username:       "unknown",
					ProfilePicture: "/default-avatar.png",
					IsVerified:     false,
				}
			}

			originalThreadMapped = &models.ThreadFeedItemApiResponse{
				ID:        tProto.OriginalThread.Id,
				Author:    originalAuthorInfo,
				Content:   tProto.OriginalThread.Content,
				CreatedAt: tProto.OriginalThread.CreatedAt.AsTime(),
			}
		}

		apiItem := models.ThreadFeedItemApiResponse{
			ID:           tProto.Id,
			Author:       authorInfo,
			Content:      tProto.Content,
			MediaUrls:    tProto.MediaUrls,
			ReplySetting: tProto.ReplySetting.String(),
			Categories:   apiCategories,
			CreatedAt:    tProto.CreatedAt.AsTime(),
			PublishedAt:  tProto.PublishedAt.AsTime(),
			Community:    communityInfo,
			Poll:         pollInfo,
			LikeCount:    tProto.LikeCount,
			ReplyCount:   tProto.ReplyCount,
			RepostCount:  tProto.RepostCount, BookmarkCount: tProto.BookmarkCount, IsLiked: tProto.IsLiked, IsBookmarked: tProto.IsBookmarked,
			IsReposted:       tProto.IsReposted,
			HasReplied:       tProto.HasReplied,
			IsPinnedByAuthor: tProto.IsPinnedByAuthor,
			IsAdvertisement:  tProto.IsAdvertisement,
			IsRepostType:     tProto.IsRepostType,
			Reposter:         reposterInfo,
			OriginalThread:   originalThreadMapped,
			ParentThreadId:   tProto.ParentThreadId,
		}
		apiThreads = append(apiThreads, apiItem)
	}

	log.Printf("[%s] Enrichment mapping completed for %d threads.", helperName, len(apiThreads))
	return apiThreads, nil
}

func FetchCommunityBatchData(ctx context.Context, communityIDs []string) (map[string]models.ThreadCommunityInfo, error) {
	helperName := "FetchCommunityBatchData"
	communityDataMap := make(map[string]models.ThreadCommunityInfo)
	if len(communityIDs) == 0 {
		return communityDataMap, nil
	}

	if config.CommunityServiceClient == nil {
		log.Printf("ERROR [%s]: Community service client is not initialized", helperName)
		return nil, fmt.Errorf("community service client is not available")
	}

	log.Printf("[%s] Fetching community details for %d IDs", helperName, len(communityIDs))

	type communityResult struct {
		id   string
		info models.ThreadCommunityInfo
		err  error
	}

	resultChan := make(chan communityResult, len(communityIDs))
	semaphore := make(chan struct{}, 5)

	var wg sync.WaitGroup

	for _, communityID := range communityIDs {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()

			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			fetchCtx, cancel := utils.WithTimeoutFromContext(ctx, 3*time.Second)
			defer cancel()

			grpcReq := &pbCommunity.GetCommunityDetailsRequest{
				CommunityId: id,
				UserId:      "",
			}

			grpcResp, err := config.CommunityServiceClient.GetCommunityDetails(fetchCtx, grpcReq)
			if err != nil {
				st, _ := status.FromError(err)
				log.Printf("ERROR [%s]: GetCommunityDetails failed for %s: %v (Code: %s)", helperName, id, err, st.Code())
				resultChan <- communityResult{id: id, err: err}
				return
			}

			if grpcResp.Community != nil {
				info := models.ThreadCommunityInfo{
					ID:   grpcResp.Community.Id,
					Name: grpcResp.Community.Name,
				}
				resultChan <- communityResult{id: id, info: info}
				log.Printf("[%s] Mapped community: %s (%s)", helperName, grpcResp.Community.Name, id)
			} else {
				log.Printf("[%s] Received nil community for ID: %s", helperName, id)
				resultChan <- communityResult{id: id, err: fmt.Errorf("community not found")}
			}
		}(communityID)
	}

	go func() {
		wg.Wait()
		close(resultChan)
	}()

	var firstError error
	for result := range resultChan {
		if result.err != nil {
			if firstError == nil {
				firstError = result.err
			}

			communityDataMap[result.id] = models.ThreadCommunityInfo{
				ID:   result.id,
				Name: "Unknown Community",
			}
		} else {
			communityDataMap[result.id] = result.info
		}
	}

	log.Printf("[%s] Successfully fetched details for %d communities (with %d fallbacks)", helperName, len(communityDataMap), len(communityIDs)-len(communityDataMap)+len(communityDataMap))
	return communityDataMap, nil
}

func FetchJoinedCommunityIDs(ctx context.Context, userID string) ([]string, error) {
	helperName := "FetchJoinedCommunityIDs"
	if userID == "" {
		return []string{}, nil
	}
	if config.CommunityServiceClient == nil {
		return nil, fmt.Errorf("community service client is not available")
	}

	grpcReq := &pbCommunity.GetJoinedCommunitiesRequest{
		UserId: userID,
		Page:   1,
		Limit:  100,
	}

	fetchCtx, cancel := utils.WithTimeoutFromContext(ctx, 3*time.Second)
	defer cancel()

	log.Printf("[%s] Calling CommunityServiceClient.GetJoinedCommunities for UserID: %s", helperName, userID)
	grpcResp, err := config.CommunityServiceClient.GetJoinedCommunities(fetchCtx, grpcReq)
	if err != nil {
		st, _ := status.FromError(err)
		log.Printf("ERROR [%s]: CommunityServiceClient.GetJoinedCommunities failed for %s: %v (Code: %s)", helperName, userID, err, st.Code())
		return nil, fmt.Errorf("failed to fetch joined community list: %w", err)
	}

	if grpcResp == nil || grpcResp.Communities == nil {
		log.Printf("[%s] Received nil response or communities list for user %s", helperName, userID)
		return []string{}, nil
	}

	communityIDs := make([]string, 0, len(grpcResp.Communities))
	for _, community := range grpcResp.Communities {
		if community != nil && community.Id != "" {
			communityIDs = append(communityIDs, community.Id)
		}
	}

	log.Printf("[%s] Found %d joined community IDs for user %s", helperName, len(communityIDs), userID)
	return communityIDs, nil
}

func FetchBlockedUserIDs(ctx context.Context, requesterUserID string) (map[string]bool, error) {
	helperName := "FetchBlockedUserIDs"
	blockedUserIDs := make(map[string]bool)

	if requesterUserID == "" {
		log.Printf("[%s] No requester user ID provided, skipping block filtering", helperName)
		return blockedUserIDs, nil
	}

	req := &pbUser.GetBlockedUsersRequest{
		UserId: requesterUserID,
		Page:   1,
		Limit:  1000,
	}

	resp, err := config.UserServiceClient.GetBlockedUsers(ctx, req)
	if err != nil {
		log.Printf("[%s] Failed to fetch blocked users for user %s: %v", helperName, requesterUserID, err)

		return blockedUserIDs, nil
	}

	for _, user := range resp.Users {
		blockedUserIDs[user.Id] = true
	}

	log.Printf("[%s] Fetched %d blocked users for user %s", helperName, len(blockedUserIDs), requesterUserID)
	return blockedUserIDs, nil
}

func FilterThreadsByBlockedUsers(threads []*pbThread.ThreadProto, blockedUserIDs map[string]bool) []*pbThread.ThreadProto {
	if len(blockedUserIDs) == 0 {
		return threads
	}

	filtered := make([]*pbThread.ThreadProto, 0, len(threads))
	blocked := 0

	for _, thread := range threads {
		isBlocked := false

		if _, exists := blockedUserIDs[thread.UserId]; exists {
			isBlocked = true
		}

		if !isBlocked && thread.ReposterId != "" {
			if _, exists := blockedUserIDs[thread.ReposterId]; exists {
				isBlocked = true
			}
		}

		if !isBlocked && thread.OriginalThread != nil && thread.OriginalThread.UserId != "" {
			if _, exists := blockedUserIDs[thread.OriginalThread.UserId]; exists {
				isBlocked = true
			}
		}

		if !isBlocked {
			filtered = append(filtered, thread)
		} else {
			blocked++
		}
	}

	log.Printf("FilterThreadsByBlockedUsers: Filtered out %d threads from blocked users, kept %d threads", blocked, len(filtered))
	return filtered
}
