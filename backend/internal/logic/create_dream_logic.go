package logic

import (
	"context"
	"time"

	"men/backend/internal/store"
	"men/backend/internal/svc"
	"men/backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateDreamLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateDreamLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateDreamLogic {
	return &CreateDreamLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateDreamLogic) CreateDream(req *types.CreateDreamRequest) (*types.CreateDreamResponse, error) {
	userID, err := requireUserID(l.ctx)
	if err != nil {
		return nil, err
	}
	if req.Content == "" {
		return nil, badRequest("content is required")
	}

	dreamID, taskID := l.svcCtx.Store.NextIDs()
	record, err := runPipeline(l.svcCtx.Store, l.svcCtx.AIService, store.UpsertDreamInput{
		ID:             dreamID,
		TaskID:         taskID,
		UserID:         userID,
		Title:          req.Title,
		Content:        req.Content,
		EmotionTags:    req.EmotionTags,
		SceneTags:      req.SceneTags,
		Status:         "processing",
		ImageStatus:    "processing",
		AnalysisStatus: "processing",
		RetryCount:     0,
		CreatedAt:      time.Now(),
	})
	if err != nil {
		return nil, mapStoreError(err)
	}

	return &types.CreateDreamResponse{
		DreamID:   record.ID,
		TaskID:    record.TaskID,
		Status:    record.Status,
		CreatedAt: record.CreatedAt.Format(time.RFC3339),
	}, nil
}
