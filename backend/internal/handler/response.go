package handler

import (
	"errors"
	"net/http"

	"men/backend/internal/logic"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func writeLogicError(r *http.Request, w http.ResponseWriter, err error) {
	var appErr *logic.AppError
	if errors.As(err, &appErr) {
		httpx.WriteJsonCtx(r.Context(), w, appErr.HTTPStatus, map[string]string{
			"code":    appErr.Code,
			"message": appErr.Message,
		})
		return
	}
	httpx.ErrorCtx(r.Context(), w, err)
}
