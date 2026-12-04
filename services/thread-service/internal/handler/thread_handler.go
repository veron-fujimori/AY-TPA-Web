package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/Acad600-TPA/WEB-VM-242/services/thread-service/internal/domain"
	pb "github.com/Acad600-TPA/WEB-VM-242/services/thread-service/proto"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/datatypes"
)

type ThreadHandler struct {
	pb.UnimplementedThreadServiceServer
	repo         domain.ThreadRepository
	categoryRepo domain.CategoryRepository
	pollRepo     domain.PollRepository
}

func NewThreadHandler(
	repo domain.ThreadRepository,
	catRepo domain.CategoryRepository,
	pollRepo domain.PollRepository,
) *ThreadHandler {
	return &ThreadHandler{
		repo:         repo,
		categoryRepo: catRepo,
		pollRepo:     pollRepo,
	}
}

func (h *ThreadHandler) CreateThread(ctx context.Context, req *pb.CreateThreadRequest) (*pb.CreateThreadResponse, error) {
	rpcName := "CreateThread"
	log.Printf("[%s] UserID: %s, Content: %s...", rpcName, req.UserId, req.Content[:min(20, len(req.Content))])

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid UserID.")
	}

	
	
	if req.IsInitiatorAdmin {
		log.Printf("[%s] Admin user detected - creating advertisement thread for UserID: %s", rpcName, req.UserId)
	} else {
		log.Printf("[%s] Regular user detected - creating regular thread for UserID: %s", rpcName, req.UserId)
	}

	if req.Content == "" && len(req.MediaUrls) == 0 && req.Poll == nil {
		return nil, status.Error(codes.InvalidArgument, "Content, media, or poll is required.")
	}
	if len(req.Content) > 2000 {
		return nil, status.Error(codes.InvalidArgument, "Content too long (max 2000).")
	}
	replySetting := req.ReplySetting
	if replySetting == pb.ReplySetting_REPLY_SETTING_UNSPECIFIED {
		replySetting = pb.ReplySetting_EVERYONE
	}

	var pollDomain *domain.Poll = nil
	if req.Poll != nil {
		if req.Poll.Question == "" {
			return nil, status.Error(codes.InvalidArgument, "Poll question empty.")
		}
		if len(req.Poll.Options) < 2 || len(req.Poll.Options) > 4 {
			return nil, status.Error(codes.InvalidArgument, "Poll needs 2-4 options.")
		}
		validOptions := []string{}
		for _, opt := range req.Poll.Options {
			if opt == "" {
				return nil, status.Error(codes.InvalidArgument, "Poll option empty.")
			}
			validOptions = append(validOptions, opt)
		}
		if req.Poll.DurationMinutes < 5 {
			return nil, status.Error(codes.InvalidArgument, "Min poll duration 5 minutes.")
		}
		optionsJson, errJson := json.Marshal(validOptions)
		if errJson != nil {
			log.Printf("[%s] Error marshalling poll opts: %v", rpcName, errJson)
			return nil, status.Error(codes.Internal, "Failed process poll data.")
		}
		now := time.Now()
		expiresAt := now.Add(time.Duration(req.Poll.DurationMinutes) * time.Minute)
		pollDomain = &domain.Poll{ID: uuid.New(), Question: req.Poll.Question, Options: datatypes.JSON(optionsJson), DurationMinutes: req.Poll.DurationMinutes, ExpiresAt: expiresAt, Status: domain.PollStatusActive}

	}

	var isScheduled bool = req.ScheduledAt != nil && req.ScheduledAt.IsValid()
	var scheduledTimePtr *time.Time = nil
	var postTime time.Time = time.Now().UTC()
	var threadStatus domain.ThreadStatus = domain.StatusPosted
	if isScheduled {
		scheduledTime := req.ScheduledAt.AsTime()
		if scheduledTime.Before(time.Now().Add(30 * time.Second)) {
			return nil, status.Error(codes.InvalidArgument, "Schedule time must be in the future.")
		}
		scheduledTimePtr = &scheduledTime
		postTime = scheduledTime.UTC()
		threadStatus = domain.StatusScheduled
	}
	var communityUUID *uuid.UUID = nil
	if req.CommunityId != "" {
		parsedUUID, errParse := uuid.Parse(req.CommunityId)
		if errParse != nil {
			return nil, status.Error(codes.InvalidArgument, "Invalid CommunityID.")
		}
		communityUUID = &parsedUUID
	}

	categoryUUIDs := make([]uuid.UUID, 0, len(req.CategoryIds))
	if len(req.CategoryIds) > 0 {
		log.Printf("[%s] Processing %d category IDs: %v", rpcName, len(req.CategoryIds), req.CategoryIds)

		for _, idStr := range req.CategoryIds {
			catID, err := uuid.Parse(idStr)
			if err != nil {
				log.Printf("WARN [%s] Invalid category ID format: %s", rpcName, idStr)
				continue
			}

			_, err = h.categoryRepo.FindByID(catID)
			if err != nil {
				log.Printf("WARN [%s] Category ID not found: %s", rpcName, idStr)
				continue
			}

			categoryUUIDs = append(categoryUUIDs, catID)
		}

		if len(categoryUUIDs) == 0 {
			log.Printf("WARN [%s] No valid categories found from request: %v", rpcName, req.CategoryIds)
			return nil, status.Error(codes.InvalidArgument, "No valid categories found")
		}

		log.Printf("[%s] Found %d valid categories", rpcName, len(categoryUUIDs))
	}

	mediaJson, _ := json.Marshal(req.MediaUrls)

	var parentThreadUUID *uuid.UUID
	if req.ParentThreadId != "" {
		parsedUUID, err := uuid.Parse(req.ParentThreadId)
		if err == nil {
			parentThreadUUID = &parsedUUID
		}
	}

	thread := &domain.Thread{
		ID: uuid.New(), UserID: userID, Content: req.Content, MediaURLs: datatypes.JSON(mediaJson),
		ReplySetting: replySetting.String(), PostedAt: postTime, ScheduledAt: scheduledTimePtr,
		CommunityID: communityUUID, Status: threadStatus, Poll: pollDomain, ParentThreadID: parentThreadUUID,
		IsAdvertisement: req.IsInitiatorAdmin, 
	}
	if thread.Poll != nil {
		thread.Poll.ThreadID = thread.ID
	}

	err = h.repo.CreateThread(thread, categoryUUIDs)
	if err != nil {
		log.Printf("ERROR [%s] Repo Create failed: %v", rpcName, err)
		return nil, status.Error(codes.Internal, "Failed to save thread.")
	}

	hashtags := extractHashtags(req.Content)
	if len(hashtags) > 0 {
		if err := h.repo.AddThreadHashtags(thread.ID, hashtags); err != nil {
			log.Printf("WARN [%s] Failed to track hashtags for thread %s: %v", rpcName, thread.ID, err)

		}
	}

	log.Printf("[%s] Thread %s created by User %s. Status: %s", rpcName, thread.ID, req.UserId, thread.Status)
	message := "Thread created."
	if isScheduled {
		message = "Thread scheduled."
	}
	return &pb.CreateThreadResponse{ThreadId: thread.ID.String(), Message: message}, nil
}

func (h *ThreadHandler) GetThreads(ctx context.Context, req *pb.GetThreadsRequest) (*pb.GetThreadsResponse, error) {
	rpcName := "GetThreads"

	page := int(req.Page)
	if page < 1 {
		page = 1
	}
	pageSize := int(req.PageSize)
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 50 {
		pageSize = 50
	}
	requesterUUID, _ := uuid.Parse(req.UserId)
	targetUserUUID, _ := uuid.Parse(req.TargetUserId)
	communityUUID, _ := uuid.Parse(req.CommunityId)
	followingUUIDs := []uuid.UUID{}
	for _, idStr := range req.FollowingIds {
		if id, err := uuid.Parse(idStr); err == nil {
			followingUUIDs = append(followingUUIDs, id)
		}
	}
	joinedCommunityUUIDs := []uuid.UUID{}
	for _, idStr := range req.JoinedCommunityIds {
		if id, err := uuid.Parse(idStr); err == nil {
			joinedCommunityUUIDs = append(joinedCommunityUUIDs, id)
		}
	}
	onlyThreads := req.OnlyThreads
	onlyReplies := req.OnlyReplies

	var threadType string
	if onlyThreads {
		threadType = "threads_only"
		log.Printf("[%s] Filter: threads only (parent_thread_id IS NULL)", rpcName)
	} else if onlyReplies {
		threadType = "replies_only"
		log.Printf("[%s] Filter: replies only (parent_thread_id IS NOT NULL)", rpcName)
	} else {
		threadType = "all"
	}

	threadsDomain, totalCount, err := h.repo.GetThreads(
		page, pageSize, req.FeedType, requesterUUID, targetUserUUID,
		communityUUID, followingUUIDs, joinedCommunityUUIDs, threadType)

	if err != nil {
		log.Printf("ERROR [%s]: Repo ListThreads failed: %v", rpcName, err)
		return nil, status.Error(codes.Internal, "Failed to list threads.")
	}
	if len(threadsDomain) == 0 {
		log.Printf("[%s] No threads found for feed '%s'", rpcName, req.FeedType)
		return &pb.GetThreadsResponse{Threads: []*pb.ThreadProto{}, HasMore: false}, nil
	}
	log.Printf("[%s] Found %d threads for feed '%s' with filter type '%s'", rpcName, len(threadsDomain), req.FeedType, threadType)

	threadsProto := make([]*pb.ThreadProto, 0, len(threadsDomain))
	for _, t := range threadsDomain {
		tProto, mapErr := mapDomainThreadToProto(t, requesterUUID, h.repo, h.pollRepo)
		if mapErr != nil {
			log.Printf("WARN [%s]: Map thread %s failed: %v", rpcName, t.ID, mapErr)
			continue
		}
		threadsProto = append(threadsProto, tProto)
	}
	log.Printf("[%s] Mapped %d threads to proto", rpcName, len(threadsProto))
	hasMore := (int64(page) * int64(pageSize)) < totalCount
	log.Printf("[%s] OK: Returning %d threads for feed '%s', HasMore: %t", rpcName, len(threadsProto), req.FeedType, hasMore)
	return &pb.GetThreadsResponse{Threads: threadsProto, HasMore: hasMore, TotalCount: totalCount}, nil
}

func (h *ThreadHandler) GetThreadDetail(ctx context.Context, req *pb.GetThreadDetailRequest) (*pb.GetThreadDetailResponse, error) {
	rpcName := "GetThreadDetail"
	log.Printf("[%s] Req ThreadID: %s, UserID: %s", rpcName, req.ThreadId, req.UserId)
	threadUUID, err := uuid.Parse(req.ThreadId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid ThreadID.")
	}
	requesterUUID, _ := uuid.Parse(req.UserId)

	threadDomain, err := h.repo.FindThreadByID(threadUUID)
	if err != nil {
		errMsg := "Failed get thread."
		code := codes.Internal
		if err.Error() == "thread tidak ditemukan" {
			errMsg = "Thread not found."
			code = codes.NotFound
		}
		log.Printf("ERROR [%s]: FindByID %s failed: %v", rpcName, req.ThreadId, err)
		return nil, status.Error(code, errMsg)
	}

	threadProto, mapErr := mapDomainThreadToProto(threadDomain, requesterUUID, h.repo, h.pollRepo)
	if mapErr != nil {
		log.Printf("ERROR [%s]: Map thread %s failed: %v", rpcName, req.ThreadId, mapErr)
		return nil, status.Error(codes.Internal, "Failed process thread data.")
	}

	log.Printf("[%s] OK: Returning detail for thread %s", rpcName, req.ThreadId)
	return &pb.GetThreadDetailResponse{Thread: threadProto}, nil
}

func (h *ThreadHandler) DeleteThread(ctx context.Context, req *pb.DeleteThreadRequest) (*emptypb.Empty, error) {
	rpcName := "DeleteThread"
	log.Printf("[%s] Req ThreadID: %s by UserID: %s", rpcName, req.ThreadId, req.UserId)
	threadUUID, errT := uuid.Parse(req.ThreadId)
	userUUID, errU := uuid.Parse(req.UserId)
	if errT != nil || errU != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid ID.")
	}

	err := h.repo.DeleteThread(threadUUID, userUUID)
	if err != nil {
		code := codes.Internal
		errMsg := "Failed to delete thread."
		if err.Error() == "thread tidak ditemukan" {
			code = codes.NotFound
			errMsg = err.Error()
		}
		if err.Error() == "permission denied" || err.Error() == "anda tidak memiliki izin untuk menghapus thread ini" {
			code = codes.PermissionDenied
			errMsg = err.Error()
		}
		log.Printf("ERROR [%s]: DeleteThread repo failed for %s: %v", rpcName, req.ThreadId, err)
		return nil, status.Error(code, errMsg)
	}
	log.Printf("[%s] OK: Thread %s deleted by User %s", rpcName, req.ThreadId, req.UserId)
	return &emptypb.Empty{}, nil
}

func (h *ThreadHandler) InteractThread(ctx context.Context, req *pb.InteractRequest) (*pb.InteractionResponse, error) {
	rpcName := "InteractThread"
	log.Printf("[%s] Req - TargetID: %s, UserID: %s, Action: %s, Type: %s, OptIdx: %d", rpcName, req.TargetId, req.UserId, req.Action, req.TargetType, req.OptionIndex)

	if req.TargetType != pb.InteractionTargetType_THREAD {
		return nil, status.Error(codes.InvalidArgument, "Target type must be THREAD.")
	}
	targetUUID, errT := uuid.Parse(req.TargetId)
	userUUID, errU := uuid.Parse(req.UserId)
	if errT != nil || errU != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid ID format.")
	}

	actionStr := req.Action.String()
	var err error
	var voteChanged bool = false

	switch req.Action {
	case pb.InteractionAction_LIKE:
		interaction := &domain.ThreadInteraction{
			ThreadID:        targetUUID,
			UserID:          userUUID,
			InteractionType: "LIKE",
		}
		err = h.repo.CreateInteraction(interaction)

	case pb.InteractionAction_UNLIKE:
		err = h.repo.DeleteInteraction(targetUUID, userUUID, "LIKE")

	case pb.InteractionAction_REPOST:

		existingRepost, errFind := h.repo.FindThreadRepost(targetUUID, userUUID)
		if errFind != nil {
			log.Printf("ERROR [%s] Failed to check for existing repost: %v", rpcName, errFind)
			return nil, status.Error(codes.Internal, "Gagal memeriksa repost yang ada")
		}

		if existingRepost != nil {
			log.Printf("INFO [%s] Repost already exists for thread %s by user %s", rpcName, targetUUID, userUUID)
			return &pb.InteractionResponse{
				Success: true,
			}, nil
		}

		interaction := &domain.ThreadInteraction{
			ThreadID:        targetUUID,
			UserID:          userUUID,
			InteractionType: "REPOST",
		}
		err = h.repo.CreateInteraction(interaction)
		if err != nil {
			break
		}

		originalThread, errFind := h.repo.FindThreadByID(targetUUID)
		if errFind != nil {
			log.Printf("WARN [%s] Failed to fetch original thread for repost: %v", rpcName, errFind)
			break
		}

		repostThread := &domain.Thread{
			ID:               uuid.New(),
			UserID:           userUUID,
			Content:          originalThread.Content,
			MediaURLs:        originalThread.MediaURLs,
			ReplySetting:     originalThread.ReplySetting,
			PostedAt:         time.Now().UTC(),
			Status:           domain.StatusPosted,
			OriginalThreadID: &targetUUID,
		}

		errCreate := h.repo.CreateThread(repostThread, []uuid.UUID{})
		if errCreate != nil {
			log.Printf("WARN [%s] Failed to create repost thread: %v", rpcName, errCreate)
		}

	case pb.InteractionAction_UNREPOST:

		repostThread, errFind := h.repo.FindThreadRepost(targetUUID, userUUID)
		if errFind != nil {
			log.Printf("ERROR [%s] Failed to find repost thread: %v", rpcName, errFind)
			err = errFind
			break
		}

		if repostThread == nil {
			log.Printf("INFO [%s] No repost found for thread %s by user %s", rpcName, targetUUID, userUUID)
			return &pb.InteractionResponse{
				Success: true,
			}, nil
		}

		err = h.repo.DeleteInteraction(targetUUID, userUUID, "REPOST")
		if err != nil {
			break
		}

		errDelete := h.repo.DeleteThread(repostThread.ID, userUUID)
		if errDelete != nil {
			log.Printf("WARN [%s] Failed to delete repost thread: %v", rpcName, errDelete)
		}

	case pb.InteractionAction_BOOKMARK:
		interaction := &domain.ThreadInteraction{
			ThreadID:        targetUUID,
			UserID:          userUUID,
			InteractionType: "BOOKMARK",
		}
		err = h.repo.CreateInteraction(interaction)
		if err != nil {
			log.Printf("ERROR [%s] CreateInteraction: %v", rpcName, err)
			return nil, status.Error(codes.Internal, "Failed to bookmark thread.")
		}

	case pb.InteractionAction_UNBOOKMARK:
		err = h.repo.DeleteInteraction(targetUUID, userUUID, "BOOKMARK")
		if err != nil {
			log.Printf("ERROR [%s] DeleteInteraction: %v", rpcName, err)
			return nil, status.Error(codes.Internal, "Failed to unbookmark thread.")
		}

	case pb.InteractionAction_VOTE:
		if req.OptionIndex < 0 {
			return nil, status.Error(codes.InvalidArgument, "Invalid vote option index.")
		}

		thread, findErr := h.repo.FindThreadByID(targetUUID)
		if findErr != nil {
			return nil, status.Error(codes.NotFound, "Thread not found.")
		}

		if thread.Poll == nil {
			return nil, status.Error(codes.FailedPrecondition, "Thread has no poll.")
		}

		if thread.Poll.Status == domain.PollStatusClosed {
			return nil, status.Error(codes.FailedPrecondition, "Poll is closed.")
		}

		var opts []string
		if thread.Poll.Options != nil {
			if unmarshalErr := json.Unmarshal(thread.Poll.Options, &opts); unmarshalErr != nil {
				return nil, status.Error(codes.Internal, "Failed to process poll options.")
			}

			if int(req.OptionIndex) >= len(opts) {
				return nil, status.Error(codes.InvalidArgument, "Vote option index out of bounds.")
			}
		} else {
			return nil, status.Error(codes.Internal, "Poll options not found.")
		}

		vote := &domain.PollVote{
			PollID:      thread.Poll.ID,
			UserID:      userUUID,
			OptionIndex: int(req.OptionIndex),
		}

		voteChanged, err = h.pollRepo.CreateOrUpdateVote(vote)

	default:
		return nil, status.Error(codes.InvalidArgument, "Unknown interaction action.")
	}

	if err != nil {
		log.Printf("ERROR [%s] Failed action %s on thread %s: %v", rpcName, actionStr, req.TargetId, err)
		return nil, status.Error(codes.Internal, "Interaction failed.")
	}

	isLiked, errLiked := h.repo.CheckInteraction(targetUUID, userUUID, "LIKE")
	if errLiked != nil {
		log.Printf("WARN [%s] Failed to check LIKE state: %v", rpcName, errLiked)
		isLiked = false
	}

	isReposted, errReposted := h.repo.CheckInteraction(targetUUID, userUUID, "REPOST")
	if errReposted != nil {
		log.Printf("WARN [%s] Failed to check REPOST state: %v", rpcName, errReposted)
		isReposted = false
	}

	isBookmarked, errBookmarked := h.repo.CheckInteraction(targetUUID, userUUID, "BOOKMARK")
	if errBookmarked != nil {
		log.Printf("WARN [%s] Failed to check BOOKMARK state: %v", rpcName, errBookmarked)
		isBookmarked = false
	}

	likeCount, errLikeCount := h.repo.GetLikeCount(targetUUID)
	if errLikeCount != nil {
		log.Printf("WARN [%s] Failed to get LIKE count: %v", rpcName, errLikeCount)
		likeCount = 0
	}

	repostCount, errRepostCount := h.repo.GetRepostCount(targetUUID)
	if errRepostCount != nil {
		log.Printf("WARN [%s] Failed to get REPOST count: %v", rpcName, errRepostCount)
		repostCount = 0
	}

	bookmarkCount, errBookmarkCount := h.repo.GetBookmarkCount(targetUUID)
	if errBookmarkCount != nil {
		log.Printf("WARN [%s] Failed to get BOOKMARK count: %v", rpcName, errBookmarkCount)
		bookmarkCount = 0
	}

	resp := &pb.InteractionResponse{
		Success:       true,
		IsLiked:       isLiked,
		IsReposted:    isReposted,
		IsBookmarked:  isBookmarked,
		LikeCount:     int32(likeCount),
		RepostCount:   int32(repostCount),
		BookmarkCount: int32(bookmarkCount),
	}

	if req.Action == pb.InteractionAction_VOTE && voteChanged {
		threadAfterVote, errAfterVote := h.repo.FindThreadByID(targetUUID)
		if errAfterVote != nil {
			log.Printf("WARN [%s] Could not fetch thread after vote: %v", rpcName, errAfterVote)
		} else if threadAfterVote != nil {
			pollProtoMsg, errMap := mapDomainThreadToProto(threadAfterVote, userUUID, h.repo, h.pollRepo)
			if errMap != nil {
				log.Printf("WARN [%s] Failed to map thread to proto after vote: %v", rpcName, errMap)
			} else if pollProtoMsg != nil && pollProtoMsg.Poll != nil {
				resp.PollResults = pollProtoMsg.Poll
			}
		}
	}

	log.Printf("[%s] OK: Action %s on thread %s by user %s", rpcName, actionStr, req.TargetId, req.UserId)
	return resp, nil
}

func (h *ThreadHandler) PinThread(ctx context.Context, req *pb.PinRequest) (*emptypb.Empty, error) {
	rpcName := "PinThread"
	log.Printf("[%s] Req ThreadID: %s by UserID: %s", rpcName, req.ThreadId, req.UserId)
	threadUUID, errT := uuid.Parse(req.ThreadId)
	userUUID, errU := uuid.Parse(req.UserId)
	if errT != nil || errU != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid ID.")
	}
	err := h.repo.PinThread(userUUID, threadUUID)
	if err != nil {
		code := codes.Internal
		errMsg := "Failed to pin thread."
		if err.Error() == "thread not found" {
			code = codes.NotFound
			errMsg = err.Error()
		}
		if err.Error() == "permission denied: not thread owner" {
			code = codes.PermissionDenied
			errMsg = err.Error()
		}
		log.Printf("ERROR [%s]: %v", rpcName, err)
		return nil, status.Error(code, errMsg)
	}
	return &emptypb.Empty{}, nil
}

func (h *ThreadHandler) UnpinThread(ctx context.Context, req *pb.PinRequest) (*emptypb.Empty, error) {
	rpcName := "UnpinThread"
	log.Printf("[%s] Req ThreadID: %s by UserID: %s", rpcName, req.ThreadId, req.UserId)
	threadUUID, errT := uuid.Parse(req.ThreadId)
	userUUID, errU := uuid.Parse(req.UserId)
	if errT != nil || errU != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid ID.")
	}
	err := h.repo.UnpinThread(userUUID, threadUUID)
	if err != nil {
		log.Printf("ERROR [%s]: %v", rpcName, err)
		return nil, status.Error(codes.Internal, "Failed to unpin thread.")
	}
	return &emptypb.Empty{}, nil
}

func (h *ThreadHandler) ListCategories(ctx context.Context, req *pb.ListCategoriesRequest) (*pb.ListCategoriesResponse, error) {
	cats, err := h.categoryRepo.ListCategories()
	if err != nil {
		return nil, status.Error(codes.Internal, "Failed get categories.")
	}
	protos := []*pb.CategoryInfo{}
	for _, c := range cats {
		protos = append(protos, mapDomainCategoryToProto(c))
	}
	return &pb.ListCategoriesResponse{Categories: protos}, nil
}


func (h *ThreadHandler) CreateCategory(ctx context.Context, req *pb.CreateCategoryRequest) (*pb.CreateCategoryResponse, error) {
	const rpcName = "CreateCategory"
	log.Printf("[%s] Creating category: %s", rpcName, req.Name)

	
	if req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "Category name is required")
	}

	
	category := &domain.Category{
		Name:        req.Name,
		Description: req.Description,
	}

	
	err := h.categoryRepo.Create(category)
	if err != nil {
		log.Printf("ERROR [%s]: Failed to create category: %v", rpcName, err)
		if strings.Contains(err.Error(), "already") {
			return nil, status.Error(codes.AlreadyExists, "Category name already exists")
		}
		return nil, status.Error(codes.Internal, "Failed to create category")
	}

	log.Printf("[%s] Successfully created category: %s (ID: %s)", rpcName, category.Name, category.ID)

	return &pb.CreateCategoryResponse{
		Category: mapDomainCategoryToProto(category),
	}, nil
}


func (h *ThreadHandler) UpdateCategory(ctx context.Context, req *pb.UpdateCategoryRequest) (*pb.UpdateCategoryResponse, error) {
	const rpcName = "UpdateCategory"
	log.Printf("[%s] Updating category: %s", rpcName, req.Id)

	
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "Category ID is required")
	}
	if req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "Category name is required")
	}

	
	categoryID, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid category ID format")
	}

	
	category, err := h.categoryRepo.FindByID(categoryID)
	if err != nil {
		log.Printf("ERROR [%s]: Category not found: %v", rpcName, err)
		return nil, status.Error(codes.NotFound, "Category not found")
	}

	
	category.Name = req.Name
	category.Description = req.Description

	
	err = h.categoryRepo.Update(category)
	if err != nil {
		log.Printf("ERROR [%s]: Failed to update category: %v", rpcName, err)
		if strings.Contains(err.Error(), "already") {
			return nil, status.Error(codes.AlreadyExists, "Category name already exists")
		}
		return nil, status.Error(codes.Internal, "Failed to update category")
	}

	log.Printf("[%s] Successfully updated category: %s (ID: %s)", rpcName, category.Name, category.ID)

	return &pb.UpdateCategoryResponse{
		Category: mapDomainCategoryToProto(category),
	}, nil
}


func (h *ThreadHandler) DeleteCategory(ctx context.Context, req *pb.DeleteCategoryRequest) (*emptypb.Empty, error) {
	const rpcName = "DeleteCategory"
	log.Printf("[%s] Deleting category: %s", rpcName, req.Id)

	
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "Category ID is required")
	}

	
	categoryID, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid category ID format")
	}

	
	_, err = h.categoryRepo.FindByID(categoryID)
	if err != nil {
		log.Printf("ERROR [%s]: Category not found: %v", rpcName, err)
		return nil, status.Error(codes.NotFound, "Category not found")
	}

	
	err = h.categoryRepo.Delete(categoryID)
	if err != nil {
		log.Printf("ERROR [%s]: Failed to delete category: %v", rpcName, err)
		return nil, status.Error(codes.Internal, "Failed to delete category")
	}

	log.Printf("[%s] Successfully deleted category: %s", rpcName, req.Id)

	return &emptypb.Empty{}, nil
}


func (h *ThreadHandler) GetCategory(ctx context.Context, req *pb.GetCategoryRequest) (*pb.GetCategoryResponse, error) {
	const rpcName = "GetCategory"
	log.Printf("[%s] Getting category: %s", rpcName, req.Id)

	
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "Category ID is required")
	}

	
	categoryID, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid category ID format")
	}

	
	category, err := h.categoryRepo.FindByID(categoryID)
	if err != nil {
		log.Printf("ERROR [%s]: Category not found: %v", rpcName, err)
		return nil, status.Error(codes.NotFound, "Category not found")
	}

	log.Printf("[%s] Successfully retrieved category: %s (ID: %s)", rpcName, category.Name, category.ID)

	return &pb.GetCategoryResponse{
		Category: mapDomainCategoryToProto(category),
	}, nil
}

func (h *ThreadHandler) GetTrendingHashtags(ctx context.Context, req *pb.GetTrendingHashtagsRequest) (*pb.GetTrendingHashtagsResponse, error) {
	const rpcName = "GetTrendingHashtags"
	log.Printf("[%s] 🔍 Request for %d trending hashtags", rpcName, req.Limit)

	hashtags, err := h.repo.GetTrendingHashtags(int(req.Limit))
	if err != nil {
		log.Printf("ERROR [%s] ❌ Failed to get trending hashtags: %v", rpcName, err)
		return nil, status.Errorf(codes.Internal, "Failed to get trending hashtags")
	}

	log.Printf("[%s] 📊 Retrieved %d hashtags from database", rpcName, len(hashtags))
	for i, h := range hashtags {
		log.Printf("[%s] 🏷️ DB Hashtag %d: Tag='%s', ThreadCount=%d", rpcName, i+1, h.Tag, h.ThreadCount)
	}

	hashtagProtos := make([]*pb.HashtagInfo, 0, len(hashtags))
	for _, h := range hashtags {
		hashtagProtos = append(hashtagProtos, &pb.HashtagInfo{
			Tag:         h.Tag,
			ThreadCount: h.ThreadCount,
		})
	}

	log.Printf("[%s] ✅ Returning %d trending hashtags", rpcName, len(hashtagProtos))
	return &pb.GetTrendingHashtagsResponse{
		Hashtags: hashtagProtos,
	}, nil
}

func extractHashtags(content string) []string {
	re := regexp.MustCompile(`#(\w+)`)
	matches := re.FindAllStringSubmatch(content, -1)
	tags := make([]string, 0, len(matches))
	for _, match := range matches {
		if len(match) > 1 {
			tags = append(tags, strings.ToLower(match[1]))
		}
	}
	return tags
}

func mapDomainCategoryToProto(cat *domain.Category) *pb.CategoryInfo {
	if cat == nil {
		return nil
	}

	return &pb.CategoryInfo{
		Id:          cat.ID.String(),
		Name:        cat.Name,
		Description: cat.Description,
	}
}

func mapDomainThreadToProto(t *domain.Thread, requesterUserID uuid.UUID, repo domain.ThreadRepository, pollRepo domain.PollRepository) (*pb.ThreadProto, error) {
	return mapDomainThreadToProtoInternal(t, requesterUserID, repo, pollRepo, false)
}

func mapDomainThreadToProtoInternal(t *domain.Thread, requesterUserID uuid.UUID, repo domain.ThreadRepository, pollRepo domain.PollRepository, skipOriginalThread bool) (*pb.ThreadProto, error) {
	rpcName := "mapDomainThreadToProto"
	if t == nil {
		return nil, fmt.Errorf("nil thread")
	}
	log.Printf("[%s] Mapping thread ID: %s for Requester: %s", rpcName, t.ID, requesterUserID)

	replySettingEnum, ok := pb.ReplySetting_value[t.ReplySetting]
	if !ok {
		replySettingEnum = int32(pb.ReplySetting_EVERYONE)
		log.Printf("WARN [%s]: Invalid ReplySetting '%s' for thread %s, defaulting to EVERYONE", rpcName, t.ReplySetting, t.ID)
	}

	categoriesProto := make([]*pb.CategoryInfo, 0, len(t.Categories))
	if t.Categories != nil {
		for _, cat := range t.Categories {
			if cat != nil {
				categoriesProto = append(categoriesProto, &pb.CategoryInfo{
					Id:   cat.ID.String(),
					Name: cat.Name,
				})
			}
		}
	}

	var mediaUrls []string
	if len(t.MediaURLs) > 0 {
		err := json.Unmarshal(t.MediaURLs, &mediaUrls)
		if err != nil {
			log.Printf("ERROR [%s]: Failed to unmarshal MediaURLs for thread %s: %v", rpcName, t.ID, err)

			mediaUrls = []string{}
		}
		log.Printf("[%s] Thread %s has %d media URLs: %v", rpcName, t.ID, len(mediaUrls), mediaUrls)
	} else {
		mediaUrls = []string{}
	}

	var communityIdStr string
	if t.CommunityID != nil {
		communityIdStr = t.CommunityID.String()
	}
	var publishedAtProto *timestamppb.Timestamp
	if !t.PostedAt.IsZero() {
		publishedAtProto = timestamppb.New(t.PostedAt)
	}
	var createdAtProto *timestamppb.Timestamp
	if !t.CreatedAt.IsZero() {
		createdAtProto = timestamppb.New(t.CreatedAt)
	}
	var scheduledAtProto *timestamppb.Timestamp
	if t.ScheduledAt != nil {
		scheduledAtProto = timestamppb.New(*t.ScheduledAt)
	}

	var isLiked, isReposted, isBookmarked, hasReplied bool
	var likeCount, repostCount, bookmarkCount, replyCount int64
	var wg sync.WaitGroup
	var firstInteractionError error

	interactionCheck := func(interactionType string, result *bool) {
		defer wg.Done()

		if requesterUserID != uuid.Nil {
			hasInteraction, err := repo.CheckInteraction(t.ID, requesterUserID, interactionType)
			if err != nil {
				log.Printf("WARN [%s]: Failed check interaction %s for thread %s user %s: %v", rpcName, interactionType, t.ID, requesterUserID, err)
				if firstInteractionError == nil {
					firstInteractionError = err
				}
				*result = false
				return
			}
			*result = hasInteraction
		} else {
			*result = false
		}
	}
	countFetch := func(fetchFunc func(uuid.UUID) (int64, error), result *int64) {
		defer wg.Done()
		count, err := fetchFunc(t.ID)
		if err != nil {
			log.Printf("WARN [%s]: Failed fetch count for thread %s: %v", rpcName, t.ID, err)
			if firstInteractionError == nil {
				firstInteractionError = err
			}
			*result = 0
			return
		}
		*result = count
	}

	var isPinned bool

	wg.Add(9)
	go interactionCheck("LIKE", &isLiked)
	go interactionCheck("REPOST", &isReposted)
	go interactionCheck("BOOKMARK", &isBookmarked)
	go func() {
		defer wg.Done()
		if requesterUserID != uuid.Nil {
			hasRepliedResult, err := repo.CheckUserHasReplied(t.ID, requesterUserID)
			if err != nil {
				log.Printf("WARN [%s]: Failed check user replied for thread %s user %s: %v", rpcName, t.ID, requesterUserID, err)
				if firstInteractionError == nil {
					firstInteractionError = err
				}
				hasReplied = false
				return
			}
			hasReplied = hasRepliedResult
		} else {
			hasReplied = false
		}
	}()
	go func() {
		defer wg.Done()
		if requesterUserID != uuid.Nil {
			isPinnedResult, err := repo.IsThreadPinnedByUser(t.ID, requesterUserID)
			if err != nil {
				log.Printf("WARN [%s]: Failed check pin status for thread %s user %s: %v", rpcName, t.ID, requesterUserID, err)
				if firstInteractionError == nil {
					firstInteractionError = err
				}
				isPinned = false
				return
			}
			isPinned = isPinnedResult
		} else {
			isPinned = false
		}
	}()
	go countFetch(repo.GetLikeCount, &likeCount)
	go countFetch(repo.GetRepostCount, &repostCount)
	go countFetch(repo.GetBookmarkCount, &bookmarkCount)
	go countFetch(repo.GetReplyCount, &replyCount)

	wg.Wait()

	if firstInteractionError != nil {
		log.Printf("WARN [%s]: Encountered error during interaction/count fetch for thread %s: %v", rpcName, t.ID, firstInteractionError)
	}

	var pollProto *pb.PollInfo = nil
	if t.Poll != nil {
		var pollOptions []string

		if t.Poll.Options != nil {
			errUnmarshalPoll := json.Unmarshal(t.Poll.Options, &pollOptions)
			if errUnmarshalPoll != nil {
				log.Printf("WARN [%s]: Failed unmarshal Poll Options for poll %s: %v. Setting empty.", rpcName, t.Poll.ID, errUnmarshalPoll)
				pollOptions = []string{}
			}
		} else {
			pollOptions = []string{}
		}

		var results map[int]int64 = make(map[int]int64)
		var totalVotes int64 = 0
		var userVoteIndex int32 = -1

		if t.Poll.ID != uuid.Nil {
			dbResults, dbTotalVotes, errPollResults := pollRepo.GetPollResults(t.Poll.ID)
			if errPollResults != nil {
				log.Printf("WARN [%s]: Failed get Poll Results for poll %s: %v", rpcName, t.Poll.ID, errPollResults)
			} else {
				results = dbResults
				totalVotes = dbTotalVotes
			}

			if requesterUserID != uuid.Nil {
				userVote, errUserVote := pollRepo.GetUserVoteForPoll(t.Poll.ID, requesterUserID)
				if errUserVote != nil {
					log.Printf("WARN [%s]: Failed get User Vote for poll %s user %s: %v", rpcName, t.Poll.ID, requesterUserID, errUserVote)
				} else if userVote != nil {
					userVoteIndex = int32(userVote.OptionIndex)
				}
			}
		}

		protoResults := make(map[int32]int64)
		for index, count := range results {
			protoResults[int32(index)] = count
		}

		pollProto = &pb.PollInfo{
			Id:            t.Poll.ID.String(),
			Question:      t.Poll.Question,
			Options:       pollOptions,
			Status:        pb.PollStatus(pb.PollStatus_value[string(t.Poll.Status)]),
			ExpiresAt:     timestamppb.New(t.Poll.ExpiresAt),
			Results:       protoResults,
			TotalVotes:    totalVotes,
			UserVoteIndex: userVoteIndex,
		}
	}
	threadProto := &pb.ThreadProto{
		Id:           t.ID.String(),
		UserId:       t.UserID.String(),
		Content:      t.Content,
		MediaUrls:    mediaUrls,
		ReplySetting: pb.ReplySetting(replySettingEnum),
		Categories:   categoriesProto,
		CreatedAt:    createdAtProto,
		PublishedAt:  publishedAtProto,
		ScheduledAt:  scheduledAtProto,
		CommunityId:  communityIdStr,
		Poll:         pollProto,

		LikeCount:     int32(likeCount),
		ReplyCount:    int32(replyCount),
		RepostCount:   int32(repostCount),
		BookmarkCount: int32(bookmarkCount),
		IsLiked:       isLiked,
		IsBookmarked:  isBookmarked,
		IsReposted:    isReposted,
		HasReplied:    hasReplied,

		IsPinnedByAuthor: isPinned,
		IsAdvertisement:  t.IsAdvertisement,

		IsRepostType: t.OriginalThreadID != nil,
		ReposterId:   t.UserID.String(),
		ParentThreadId: func() string {
			if t.ParentThreadID != nil {
				return t.ParentThreadID.String()
			}
			return ""
		}(),
	}

	if t.OriginalThreadID != nil && !skipOriginalThread {
		originalThread, err := repo.FindThreadByID(*t.OriginalThreadID)
		if err == nil && originalThread != nil {

			origThreadProto, err := mapDomainThreadToProtoInternal(originalThread, requesterUserID, repo, pollRepo, true)
			if err == nil {
				threadProto.OriginalThread = origThreadProto
			} else {
				log.Printf("WARN [%s] Error mapping original thread %s: %v", rpcName, *t.OriginalThreadID, err)
			}
		} else {
			log.Printf("WARN [%s] Could not find original thread %s: %v", rpcName, *t.OriginalThreadID, err)
		}
	}

	log.Printf("[%s] Successfully mapped thread ID: %s", rpcName, t.ID)
	return threadProto, nil
}

func (h *ThreadHandler) GetBookmarkedThreads(ctx context.Context, req *pb.GetBookmarkedThreadsRequest) (*pb.GetThreadsResponse, error) {
	rpcName := "GetBookmarkedThreads"
	log.Printf("[%s] Req UserID: %s, Page: %d, PageSize: %d", rpcName, req.UserId, req.Page, req.PageSize)

	userUUID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid UserID format.")
	}

	page := int(req.Page)
	if page < 1 {
		page = 1
	}

	pageSize := int(req.PageSize)
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 50 {
		pageSize = 50
	}

	threadsDomain, totalCount, err := h.repo.GetUserBookmarks(userUUID, page, pageSize)
	if err != nil {
		log.Printf("ERROR [%s]: Repo GetUserBookmarks failed: %v", rpcName, err)
		return nil, status.Error(codes.Internal, "Failed to get bookmarked threads.")
	}

	if len(threadsDomain) == 0 {
		log.Printf("[%s] No bookmarked threads found for user %s", rpcName, req.UserId)
		return &pb.GetThreadsResponse{Threads: []*pb.ThreadProto{}, HasMore: false}, nil
	}

	threadsProto := make([]*pb.ThreadProto, 0, len(threadsDomain))
	for _, t := range threadsDomain {
		tProto, mapErr := mapDomainThreadToProto(t, userUUID, h.repo, h.pollRepo)
		if mapErr != nil {
			log.Printf("WARN [%s]: Map thread %s failed: %v", rpcName, t.ID, mapErr)
			continue
		}
		threadsProto = append(threadsProto, tProto)
	}

	hasMore := (int64(page) * int64(pageSize)) < totalCount
	log.Printf("[%s] OK: Returning %d bookmarked threads, HasMore: %t", rpcName, len(threadsProto), hasMore)

	return &pb.GetThreadsResponse{
		Threads: threadsProto,
		HasMore: hasMore,
	}, nil
}

func (h *ThreadHandler) GetThreadReplies(ctx context.Context, req *pb.GetThreadRepliesRequest) (*pb.GetThreadRepliesResponse, error) {
	rpcName := "GetThreadReplies"
	log.Printf("[%s] Request for replies to thread: %s", rpcName, req.ThreadId)

	threadUUID, err := uuid.Parse(req.ThreadId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Invalid thread ID format")
	}

	page := int(req.Page)
	if page < 1 {
		page = 1
	}

	pageSize := int(req.PageSize)
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	requesterUUID, _ := uuid.Parse(req.UserId)

	replies, totalCount, err := h.repo.GetThreadReplies(threadUUID, page, pageSize)
	if err != nil {
		log.Printf("ERROR [%s] Failed to get replies: %v", rpcName, err)
		return nil, status.Error(codes.Internal, "Failed to fetch thread replies")
	}

	repliesProto := make([]*pb.ThreadProto, 0, len(replies))
	for _, reply := range replies {
		replyProto, mapErr := mapDomainThreadToProto(reply, requesterUUID, h.repo, h.pollRepo)
		if mapErr != nil {
			log.Printf("WARN [%s] Failed to map reply %s: %v", rpcName, reply.ID, mapErr)
			continue
		}
		repliesProto = append(repliesProto, replyProto)
	}

	hasMore := (int64(page) * int64(pageSize)) < totalCount

	log.Printf("[%s] Returning %d replies for thread %s (hasMore: %t)",
		rpcName, len(repliesProto), req.ThreadId, hasMore)

	return &pb.GetThreadRepliesResponse{
		Replies: repliesProto,
		HasMore: hasMore,
		Total:   totalCount,
	}, nil
}

func (h *ThreadHandler) SearchThreads(ctx context.Context, req *pb.SearchThreadsRequest) (*pb.SearchThreadsResponse, error) {
	rpcName := "SearchThreads"
	log.Printf("[%s] Search request - query: '%s', page: %d, limit: %d, sortBy: %s",
		rpcName, req.Query, req.Page, req.Limit, req.SortBy)

	if req.Query == "" {
		return nil, status.Error(codes.InvalidArgument, "Search query cannot be empty")
	}

	page := int(req.Page)
	if page < 1 {
		page = 1
	}

	limit := int(req.Limit)
	if limit < 1 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}

	sortBy := req.SortBy
	if sortBy == "" {
		sortBy = "relevance"
	}

	requesterUUID, _ := uuid.Parse(req.RequesterId)

	threads, totalCount, err := h.repo.SearchThreads(req.Query, page, limit, sortBy, requesterUUID)
	if err != nil {
		log.Printf("ERROR [%s] Failed to search threads: %v", rpcName, err)
		return nil, status.Error(codes.Internal, "Failed to search threads")
	}

	threadsProto := make([]*pb.ThreadProto, 0, len(threads))
	for _, thread := range threads {
		threadProto, mapErr := mapDomainThreadToProto(thread, requesterUUID, h.repo, h.pollRepo)
		if mapErr != nil {
			log.Printf("WARN [%s] Failed to map thread %s: %v", rpcName, thread.ID, mapErr)
			continue
		}
		threadsProto = append(threadsProto, threadProto)
	}

	hasMore := (int64(page) * int64(limit)) < totalCount

	log.Printf("[%s] Returning %d threads (hasMore: %t, total: %d) for query: '%s'",
		rpcName, len(threadsProto), hasMore, totalCount, req.Query)

	return &pb.SearchThreadsResponse{
		Threads: threadsProto,
		HasMore: hasMore,
		Total:   totalCount,
	}, nil
}

func (h *ThreadHandler) SearchMedia(ctx context.Context, req *pb.SearchMediaRequest) (*pb.SearchMediaResponse, error) {
	rpcName := "SearchMedia"
	log.Printf("[%s] Search media request - query: '%s', page: %d, limit: %d",
		rpcName, req.Query, req.Page, req.Limit)

	page := int(req.Page)
	if page < 1 {
		page = 1
	}

	limit := int(req.Limit)
	if limit < 1 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}

	requesterUUID, _ := uuid.Parse(req.RequesterId)

	threads, totalCount, err := h.repo.SearchMedia(req.Query, page, limit, requesterUUID)
	if err != nil {
		log.Printf("ERROR [%s] Failed to search media: %v", rpcName, err)
		return nil, status.Error(codes.Internal, "Failed to search media")
	}

	threadsProto := make([]*pb.ThreadProto, 0, len(threads))
	for _, thread := range threads {
		threadProto, mapErr := mapDomainThreadToProto(thread, requesterUUID, h.repo, h.pollRepo)
		if mapErr != nil {
			log.Printf("WARN [%s] Failed to map thread %s: %v", rpcName, thread.ID, mapErr)
			continue
		}
		threadsProto = append(threadsProto, threadProto)
	}

	hasMore := (int64(page) * int64(limit)) < totalCount

	log.Printf("[%s] Returning %d media threads (hasMore: %t, total: %d) for query: '%s'",
		rpcName, len(threadsProto), hasMore, totalCount, req.Query)

	return &pb.SearchMediaResponse{
		Threads: threadsProto,
		HasMore: hasMore,
		Total:   totalCount,
	}, nil
}

func (h *ThreadHandler) GetThreadsByHashtag(ctx context.Context, req *pb.GetThreadsByHashtagRequest) (*pb.GetThreadsByHashtagResponse, error) {
	rpcName := "GetThreadsByHashtag"
	log.Printf("[%s] Hashtag request - hashtag: '%s', page: %d, limit: %d",
		rpcName, req.Hashtag, req.Page, req.Limit)

	if req.Hashtag == "" {
		return nil, status.Error(codes.InvalidArgument, "Hashtag cannot be empty")
	}

	page := int(req.Page)
	if page < 1 {
		page = 1
	}

	limit := int(req.Limit)
	if limit < 1 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}

	requesterUUID, _ := uuid.Parse(req.RequesterId)

	threads, totalCount, err := h.repo.GetThreadsByHashtag(req.Hashtag, page, limit, requesterUUID)
	if err != nil {
		log.Printf("ERROR [%s] Failed to get threads by hashtag: %v", rpcName, err)
		return nil, status.Error(codes.Internal, "Failed to get threads by hashtag")
	}

	threadsProto := make([]*pb.ThreadProto, 0, len(threads))
	for _, thread := range threads {
		threadProto, mapErr := mapDomainThreadToProto(thread, requesterUUID, h.repo, h.pollRepo)
		if mapErr != nil {
			log.Printf("WARN [%s] Failed to map thread %s: %v", rpcName, thread.ID, mapErr)
			continue
		}
		threadsProto = append(threadsProto, threadProto)
	}

	hasMore := (int64(page) * int64(limit)) < totalCount

	log.Printf("[%s] Returning %d threads (hasMore: %t, total: %d) for hashtag: '%s'",
		rpcName, len(threadsProto), hasMore, totalCount, req.Hashtag)

	return &pb.GetThreadsByHashtagResponse{
		Threads: threadsProto,
		HasMore: hasMore,
		Total:   totalCount,
	}, nil
}
