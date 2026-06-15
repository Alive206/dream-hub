package logic

import (
	"context"
	"fmt"
	"strings"

	"men/backend/internal/svc"
	"men/backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetDreamDashboardLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetDreamDashboardLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetDreamDashboardLogic {
	return &GetDreamDashboardLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetDreamDashboardLogic) GetDreamDashboard() (resp *types.DreamDashboardResponse, err error) {
	userID, err := requireUserID(l.ctx)
	if err != nil {
		return nil, err
	}

	result, err := l.svcCtx.Store.List(userID, 1, 200)
	if err != nil {
		return nil, mapStoreError(err)
	}

	total := result.Total
	success := 0
	pending := 0
	retryCount := 0
	emotionCount := make(map[string]int)
	totalEmotionVotes := 0
	for _, record := range result.Records {
		switch record.Status {
		case "succeeded":
			success++
		case "processing":
			pending++
		}
		retryCount += record.RetryCount
		for _, emotion := range record.Analysis.Emotions {
			normalized := strings.TrimSpace(emotion)
			if normalized == "" {
				continue
			}
			emotionCount[normalized]++
			totalEmotionVotes++
		}
	}

	featuredTitle := "还没有梦境记录"
	featuredID := ""
	featuredImage := ""
	featuredSummary := "开始记录你的第一个梦境，DreamHub 会自动生成图像与解析。"
	suggestion := "连续记录 5 个梦境可得到更稳定的情绪趋势洞察。"
	if len(result.Records) > 0 {
		featured := result.Records[0]
		featuredID = featured.ID
		if strings.TrimSpace(featured.Title) != "" {
			featuredTitle = featured.Title
		} else {
			featuredTitle = featured.Content
		}
		featuredImage = featured.ImageURL
		if strings.TrimSpace(featured.Analysis.Summary) != "" {
			featuredSummary = featured.Analysis.Summary
		} else {
			featuredSummary = "梦境正在解析中，稍后回来查看完整洞察。"
		}
		if strings.TrimSpace(featured.Analysis.Advice) != "" {
			suggestion = featured.Analysis.Advice
		}
	}

	archive := make([]types.DreamListItem, 0, min(len(result.Records), 6))
	for index, record := range result.Records {
		if index >= 6 {
			break
		}
		title := record.Title
		if strings.TrimSpace(title) == "" {
			title = "未命名梦境"
		}
		archive = append(archive, types.DreamListItem{
			DreamID:      record.ID,
			Title:        title,
			Status:       record.Status,
			ThumbnailURL: record.ImageURL,
			CreatedAt:    record.CreatedAt.Format("2006-01-02 15:04"),
		})
	}

	emotions := make([]types.EmotionMetric, 0, 4)
	if totalEmotionVotes > 0 {
		for emotion, count := range emotionCount {
			ratio := int(float64(count) * 100 / float64(totalEmotionVotes))
			emotions = append(emotions, types.EmotionMetric{
				Emotion: emotion,
				Ratio:   ratio,
			})
		}
	}
	if len(emotions) == 0 {
		emotions = []types.EmotionMetric{
			{Emotion: "愉悦", Ratio: 45},
			{Emotion: "平静", Ratio: 30},
			{Emotion: "紧张", Ratio: 15},
			{Emotion: "恐惧", Ratio: 10},
		}
	}

	resp = &types.DreamDashboardResponse{
		GreetingTitle:    "Good Night, Starlight",
		GreetingSubtitle: fmt.Sprintf("已记录 %d 条梦境，继续探索潜意识", total),
		FeaturedDreamId:  featuredID,
		FeaturedDream:    featuredTitle,
		FeaturedImageUrl: featuredImage,
		FeaturedSummary:  featuredSummary,
		InsightMetrics: []types.InsightMetric{
			{Label: "本周记录", Value: total},
			{Label: "解析成功", Value: success},
			{Label: "处理中", Value: pending},
			{Label: "重试次数", Value: retryCount},
		},
		EmotionMetrics: emotions,
		Suggestion:     suggestion,
		Tools: []types.LucidTool{
			{Name: "现实检验", Description: "每隔 60 分钟提醒你进行现实检验训练", Status: "ready", Action: "开始"},
			{Name: "梦境稳定", Description: "睡前进行 3 分钟呼吸提示，提升清醒梦概率", Status: "ready", Action: "设置"},
		},
		Archive: archive,
	}

	return resp, nil
}
