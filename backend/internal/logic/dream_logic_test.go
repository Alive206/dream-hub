package logic

import (
	"context"
	"path/filepath"
	"testing"

	"men/backend/internal/ai"
	"men/backend/internal/middleware"
	"men/backend/internal/store"
	"men/backend/internal/svc"
	"men/backend/internal/types"
)

func newTestCreateLogic(t *testing.T, userID string) *CreateDreamLogic {
	t.Helper()
	dataFile := filepath.Join(t.TempDir(), "dream_records.json")
	st, err := store.NewMemoryStore(dataFile)
	if err != nil {
		t.Fatalf("failed to init store: %v", err)
	}
	svcCtx := &svc.ServiceContext{
		Store:     st,
		AIService: ai.NewMockService(),
	}
	ctx := context.WithValue(context.Background(), middleware.UserIDContextKey, userID)
	return NewCreateDreamLogic(ctx, svcCtx)
}

func TestCreateAndGetDream(t *testing.T) {
	createLogic := newTestCreateLogic(t, "u1")
	createResp, err := createLogic.CreateDream(&types.CreateDreamRequest{
		Title:   "dream",
		Content: "I dreamed about ocean and school.",
	})
	if err != nil {
		t.Fatalf("create dream failed: %v", err)
	}
	if createResp.DreamID == "" || createResp.TaskID == "" {
		t.Fatalf("expected IDs in create response")
	}

	detailLogic := NewGetDreamDetailLogic(createLogic.ctx, createLogic.svcCtx)
	detail, err := detailLogic.GetDreamDetail(&types.DreamIdPath{DreamId: createResp.DreamID})
	if err != nil {
		t.Fatalf("get detail failed: %v", err)
	}
	if detail.Status != "succeeded" {
		t.Fatalf("expected succeeded status, got %s", detail.Status)
	}
	if detail.ImageURL == "" {
		t.Fatalf("expected image url")
	}
}

func TestListDeleteAndRetry(t *testing.T) {
	createLogic := newTestCreateLogic(t, "u1")
	createResp, err := createLogic.CreateDream(&types.CreateDreamRequest{
		Title:   "failing dream",
		Content: "fail-image should fail image generation",
	})
	if err != nil {
		t.Fatalf("create dream failed: %v", err)
	}

	listLogic := NewListDreamsLogic(createLogic.ctx, createLogic.svcCtx)
	listResp, err := listLogic.ListDreams(&types.ListDreamsRequest{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("list dreams failed: %v", err)
	}
	if listResp.Total != 1 {
		t.Fatalf("expected 1 record, got %d", listResp.Total)
	}

	statusLogic := NewGetDreamStatusLogic(createLogic.ctx, createLogic.svcCtx)
	status, err := statusLogic.GetDreamStatus(&types.DreamIdPath{DreamId: createResp.DreamID})
	if err != nil {
		t.Fatalf("get status failed: %v", err)
	}
	if status.Status == "succeeded" {
		t.Fatalf("expected non-succeeded status for failing content")
	}

	retryLogic := NewRetryDreamLogic(createLogic.ctx, createLogic.svcCtx)
	retryResp, err := retryLogic.RetryDream(&types.DreamIdPath{DreamId: createResp.DreamID})
	if err != nil {
		t.Fatalf("retry failed: %v", err)
	}
	if retryResp.TaskID == createResp.TaskID {
		t.Fatalf("expected new task id after retry")
	}

	deleteLogic := NewDeleteDreamLogic(createLogic.ctx, createLogic.svcCtx)
	if _, err := deleteLogic.DeleteDream(&types.DreamIdPath{DreamId: createResp.DreamID}); err != nil {
		t.Fatalf("delete failed: %v", err)
	}

	listAfterDelete, err := listLogic.ListDreams(&types.ListDreamsRequest{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("list after delete failed: %v", err)
	}
	if listAfterDelete.Total != 0 {
		t.Fatalf("expected 0 records after delete, got %d", listAfterDelete.Total)
	}
}
