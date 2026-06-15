package logic

import (
	"context"

	"men/backend/internal/store"
	"men/backend/internal/svc"
	"men/backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RetryDreamLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRetryDreamLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RetryDreamLogic {
	return &RetryDreamLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RetryDreamLogic) RetryDream(req *types.DreamIdPath) (*types.RetryDreamResponse, error) {
	userID, err := requireUserID(l.ctx)
	if err != nil {
		return nil, err
	}

	record, err := l.svcCtx.Store.Get(userID, req.DreamId)
	if err != nil {
		return nil, mapStoreError(err)
	}
	_, taskID := l.svcCtx.Store.NextIDs()

	updated, err := runPipeline(l.svcCtx.Store, l.svcCtx.AIService, store.UpsertDreamInput{
		ID:             record.ID,
		TaskID:         taskID,
		UserID:         record.UserID,
		Title:          record.Title,
		Content:        record.Content,
		EmotionTags:    record.EmotionTags,
		SceneTags:      record.SceneTags,
		Status:         "processing",
		ImageStatus:    "processing",
		AnalysisStatus: "processing",
		RetryCount:     record.RetryCount + 1,
		CreatedAt:      record.CreatedAt,
	})
	if err != nil {
		return nil, mapStoreError(err)
	}

	return &types.RetryDreamResponse{
		DreamID: updated.ID,
		TaskID:  updated.TaskID,
		Status:  updated.Status,
	}, nil
}
