package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"men/backend/internal/logic"
	"men/backend/internal/svc"
	"men/backend/internal/types"
)

func GetDreamDetailHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.DreamIdPath
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := logic.NewGetDreamDetailLogic(r.Context(), svcCtx)
		resp, err := l.GetDreamDetail(&req)
		if err != nil {
			writeLogicError(r, w, err)
			return
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
