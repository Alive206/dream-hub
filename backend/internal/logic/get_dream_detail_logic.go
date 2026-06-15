package logic

import (
	"context"
	"time"

	"men/backend/internal/svc"
	"men/backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetDreamDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetDreamDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetDreamDetailLogic {
	return &GetDreamDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetDreamDetailLogic) GetDreamDetail(req *types.DreamIdPath) (*types.DreamDetailResponse, error) {
	userID, err := requireUserID(l.ctx)
	if err != nil {
		return nil, err
	}

	record, err := l.svcCtx.Store.Get(userID, req.DreamId)
	if err != nil {
		return nil, mapStoreError(err)
	}

	return &types.DreamDetailResponse{
		DreamID:  record.ID,
		Title:    record.Title,
		Content:  record.Content,
		ImageURL: record.ImageURL,
		Analysis: types.DreamAnalysis{
			Summary:  record.Analysis.Summary,
			Symbols:  record.Analysis.Symbols,
			Emotions: record.Analysis.Emotions,
			Advice:   record.Analysis.Advice,
		},
		Status:    record.Status,
		CreatedAt: record.CreatedAt.Format(time.RFC3339),
	}, nil
}
