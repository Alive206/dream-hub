package logic

import (
	"context"
	"time"

	"men/backend/internal/svc"
	"men/backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListDreamsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListDreamsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListDreamsLogic {
	return &ListDreamsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListDreamsLogic) ListDreams(req *types.ListDreamsRequest) (*types.ListDreamsResponse, error) {
	userID, err := requireUserID(l.ctx)
	if err != nil {
		return nil, err
	}

	page := req.Page
	pageSize := req.PageSize
	result, err := l.svcCtx.Store.List(userID, page, pageSize)
	if err != nil {
		return nil, mapStoreError(err)
	}

	items := make([]types.DreamListItem, 0, len(result.Records))
	for _, record := range result.Records {
		items = append(items, types.DreamListItem{
			DreamID:      record.ID,
			Title:        record.Title,
			Status:       record.Status,
			ThumbnailURL: record.ImageURL,
			CreatedAt:    record.CreatedAt.Format(time.RFC3339),
		})
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}

	return &types.ListDreamsResponse{
		List:     items,
		Total:    result.Total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}
