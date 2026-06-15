package logic

import (
	"context"
	"time"

	"men/backend/internal/svc"
	"men/backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetDreamStatusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetDreamStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetDreamStatusLogic {
	return &GetDreamStatusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetDreamStatusLogic) GetDreamStatus(req *types.DreamIdPath) (*types.DreamStatusResponse, error) {
	userID, err := requireUserID(l.ctx)
	if err != nil {
		return nil, err
	}

	record, err := l.svcCtx.Store.Get(userID, req.DreamId)
	if err != nil {
		return nil, mapStoreError(err)
	}

	return &types.DreamStatusResponse{
		DreamID:        record.ID,
		Status:         record.Status,
		ImageStatus:    record.ImageStatus,
		AnalysisStatus: record.AnalysisStatus,
		UpdatedAt:      record.UpdatedAt.Format(time.RFC3339),
	}, nil
}
