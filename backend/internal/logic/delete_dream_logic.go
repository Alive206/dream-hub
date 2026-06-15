package logic

import (
	"context"

	"men/backend/internal/svc"
	"men/backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteDreamLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteDreamLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteDreamLogic {
	return &DeleteDreamLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteDreamLogic) DeleteDream(req *types.DreamIdPath) (*types.OkResponse, error) {
	userID, err := requireUserID(l.ctx)
	if err != nil {
		return nil, err
	}

	if err := l.svcCtx.Store.Delete(userID, req.DreamId); err != nil {
		return nil, mapStoreError(err)
	}

	return &types.OkResponse{Ok: true}, nil
}
