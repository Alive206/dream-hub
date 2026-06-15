package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

var (
	ErrNotFound  = errors.New("record not found")
	ErrForbidden = errors.New("record forbidden")
)

type DreamRecord struct {
	ID             string              `json:"id"`
	TaskID         string              `json:"taskId"`
	UserID         string              `json:"userId"`
	Title          string              `json:"title"`
	Content        string              `json:"content"`
	EmotionTags    []string            `json:"emotionTags"`
	SceneTags      []string            `json:"sceneTags"`
	ImageURL       string              `json:"imageUrl"`
	Analysis       DreamAnalysisRecord `json:"analysis"`
	Status         string              `json:"status"`
	ImageStatus    string              `json:"imageStatus"`
	AnalysisStatus string              `json:"analysisStatus"`
	RetryCount     int                 `json:"retryCount"`
	ErrorCode      string              `json:"errorCode"`
	ErrorMessage   string              `json:"errorMessage"`
	Deleted        bool                `json:"deleted"`
	CreatedAt      time.Time           `json:"createdAt"`
	UpdatedAt      time.Time           `json:"updatedAt"`
}

type DreamAnalysisRecord struct {
	Summary  string   `json:"summary"`
	Symbols  []string `json:"symbols"`
	Emotions []string `json:"emotions"`
	Advice   string   `json:"advice"`
}

type ListResult struct {
	Records []DreamRecord
	Total   int
}

type UpsertDreamInput struct {
	ID             string
	TaskID         string
	UserID         string
	Title          string
	Content        string
	EmotionTags    []string
	SceneTags      []string
	ImageURL       string
	Analysis       DreamAnalysisRecord
	Status         string
	ImageStatus    string
	AnalysisStatus string
	RetryCount     int
	ErrorCode      string
	ErrorMessage   string
	CreatedAt      time.Time
}

type DreamStore interface {
	NextIDs() (string, string)
	Upsert(input UpsertDreamInput) (DreamRecord, error)
	Get(userID, dreamID string) (DreamRecord, error)
	List(userID string, page, pageSize int) (ListResult, error)
	Delete(userID, dreamID string) error
}

type persistentState struct {
	Seq     uint64                 `json:"seq"`
	Records map[string]DreamRecord `json:"records"`
}

type MemoryStore struct {
	mu       sync.RWMutex
	seq      uint64
	records  map[string]DreamRecord
	filePath string
}

func NewMemoryStore(filePath string) (*MemoryStore, error) {
	s := &MemoryStore{
		records:  make(map[string]DreamRecord),
		filePath: filePath,
	}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

func (m *MemoryStore) NextIDs() (string, string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.seq++
	return fmt.Sprintf("drm_%d", m.seq), fmt.Sprintf("tsk_%d", m.seq)
}

func (m *MemoryStore) Upsert(input UpsertDreamInput) (DreamRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	existing, ok := m.records[input.ID]
	if !ok {
		existing = DreamRecord{
			ID:        input.ID,
			CreatedAt: input.CreatedAt,
		}
		if existing.CreatedAt.IsZero() {
			existing.CreatedAt = now
		}
	}

	record := DreamRecord{
		ID:             input.ID,
		TaskID:         input.TaskID,
		UserID:         input.UserID,
		Title:          input.Title,
		Content:        input.Content,
		EmotionTags:    append([]string{}, input.EmotionTags...),
		SceneTags:      append([]string{}, input.SceneTags...),
		ImageURL:       input.ImageURL,
		Analysis:       input.Analysis,
		Status:         input.Status,
		ImageStatus:    input.ImageStatus,
		AnalysisStatus: input.AnalysisStatus,
		RetryCount:     input.RetryCount,
		ErrorCode:      input.ErrorCode,
		ErrorMessage:   input.ErrorMessage,
		Deleted:        existing.Deleted,
		CreatedAt:      existing.CreatedAt,
		UpdatedAt:      now,
	}
	m.records[input.ID] = record

	if err := m.saveLocked(); err != nil {
		return DreamRecord{}, err
	}
	return record, nil
}

func (m *MemoryStore) Get(userID, dreamID string) (DreamRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	record, ok := m.records[dreamID]
	if !ok || record.Deleted {
		return DreamRecord{}, ErrNotFound
	}
	if record.UserID != userID {
		return DreamRecord{}, ErrForbidden
	}
	return record, nil
}

func (m *MemoryStore) List(userID string, page, pageSize int) (ListResult, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}

	records := make([]DreamRecord, 0)
	for _, r := range m.records {
		if r.UserID == userID && !r.Deleted {
			records = append(records, r)
		}
	}
	sort.Slice(records, func(i, j int) bool {
		return records[i].CreatedAt.After(records[j].CreatedAt)
	})

	total := len(records)
	start := (page - 1) * pageSize
	if start >= total {
		return ListResult{Records: []DreamRecord{}, Total: total}, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return ListResult{Records: records[start:end], Total: total}, nil
}

func (m *MemoryStore) Delete(userID, dreamID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	record, ok := m.records[dreamID]
	if !ok || record.Deleted {
		return ErrNotFound
	}
	if record.UserID != userID {
		return ErrForbidden
	}
	record.Deleted = true
	record.UpdatedAt = time.Now()
	m.records[dreamID] = record
	return m.saveLocked()
}

func (m *MemoryStore) load() error {
	if m.filePath == "" {
		return nil
	}
	data, err := os.ReadFile(m.filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	var state persistentState
	if err := json.Unmarshal(data, &state); err != nil {
		return err
	}
	m.seq = state.Seq
	if state.Records != nil {
		m.records = state.Records
	}
	return nil
}

func (m *MemoryStore) saveLocked() error {
	if m.filePath == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(m.filePath), 0o755); err != nil {
		return err
	}

	state := persistentState{
		Seq:     m.seq,
		Records: m.records,
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(m.filePath, data, 0o644)
}
