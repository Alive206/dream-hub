package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"men/backend/internal/logic"
	"men/backend/internal/svc"
)

func GetDreamDashboardHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := logic.NewGetDreamDashboardLogic(r.Context(), svcCtx)
		resp, err := l.GetDreamDashboard()
		if err != nil {
			writeLogicError(r, w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
