package logic

import (
	"men/backend/internal/ai"
	"men/backend/internal/store"
)

func runPipeline(st store.DreamStore, aiModel ai.Service, input store.UpsertDreamInput) (store.DreamRecord, error) {
	imageURL, imgErr := aiModel.GenerateImage(input.Content)
	analysis, analysisErr := aiModel.AnalyzeDream(input.Content, input.EmotionTags, input.SceneTags)

	input.ImageURL = imageURL
	input.Analysis = store.DreamAnalysisRecord{
		Summary:  analysis.Summary,
		Symbols:  analysis.Symbols,
		Emotions: analysis.Emotions,
		Advice:   analysis.Advice,
	}
	input.ErrorCode = ""
	input.ErrorMessage = ""

	switch {
	case imgErr == nil && analysisErr == nil:
		input.Status = "succeeded"
		input.ImageStatus = "succeeded"
		input.AnalysisStatus = "succeeded"
	case imgErr != nil && analysisErr != nil:
		input.Status = "failed"
		input.ImageStatus = "failed"
		input.AnalysisStatus = "failed"
		input.ErrorCode = "AI_BOTH_502_FAILED"
		input.ErrorMessage = imgErr.Error() + "; " + analysisErr.Error()
	case imgErr != nil:
		input.Status = "partial_failed"
		input.ImageStatus = "failed"
		input.AnalysisStatus = "succeeded"
		input.ErrorCode = "AI_IMAGE_502_FAILED"
		input.ErrorMessage = imgErr.Error()
	default:
		input.Status = "partial_failed"
		input.ImageStatus = "succeeded"
		input.AnalysisStatus = "failed"
		input.ErrorCode = "AI_LLM_502_FAILED"
		input.ErrorMessage = analysisErr.Error()
	}

	return st.Upsert(input)
}
