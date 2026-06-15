package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"men/backend/internal/logic"
	"men/backend/internal/svc"
	"men/backend/internal/types"
)

func CreateDreamHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.CreateDreamRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := logic.NewCreateDreamLogic(r.Context(), svcCtx)
		resp, err := l.CreateDream(&req)
		if err != nil {
			writeLogicError(r, w, err)
			return
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
