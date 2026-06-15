export type CreateDreamRequest = {
  title: string;
  content: string;
  emotionTags?: string[];
  sceneTags?: string[];
};

export type CreateDreamResponse = {
  dreamId: string;
  taskId: string;
  status: string;
  createdAt: string;
};

export type DreamStatus = {
  dreamId: string;
  status: string;
  imageStatus: string;
  analysisStatus: string;
  updatedAt: string;
};

export type DreamAnalysis = {
  summary: string;
  symbols: string[];
  emotions: string[];
  advice: string;
};

export type DreamDetail = {
  dreamId: string;
  title: string;
  content: string;
  imageUrl: string;
  analysis: DreamAnalysis;
  status: string;
  createdAt: string;
};

export type DreamListItem = {
  dreamId: string;
  title: string;
  status: string;
  thumbnailUrl: string;
  createdAt: string;
};

export type DreamListResponse = {
  list: DreamListItem[];
  total: number;
  page: number;
  pageSize: number;
};

export type InsightMetric = {
  label: string;
  value: number;
};

export type EmotionMetric = {
  emotion: string;
  ratio: number;
};

export type LucidTool = {
  name: string;
  description: string;
  status: string;
  action: string;
};

export type DreamDashboard = {
  greetingTitle: string;
  greetingSubtitle: string;
  featuredDreamId: string;
  featuredDream: string;
  featuredImageUrl: string;
  featuredSummary: string;
  insightMetrics: InsightMetric[];
  emotionMetrics: EmotionMetric[];
  suggestion: string;
  tools: LucidTool[];
  archive: DreamListItem[];
};

const API_BASE = "/api/v1";

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(`${API_BASE}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      "Authorization": "Bearer demo-user",
      ...(init?.headers ?? {})
    }
  });
  if (!response.ok) {
    throw new Error(`request failed: ${response.status}`);
  }
  return response.json() as Promise<T>;
}

export function createDream(payload: CreateDreamRequest) {
  return request<CreateDreamResponse>("/dreams", {
    method: "POST",
    body: JSON.stringify(payload)
  });
}

export function getDreamStatus(dreamId: string) {
  return request<DreamStatus>(`/dreams/${dreamId}/status`);
}

export function getDreamDetail(dreamId: string) {
  return request<DreamDetail>(`/dreams/${dreamId}`);
}

export function listDreams(page = 1, pageSize = 20) {
  return request<DreamListResponse>(`/dreams?page=${page}&pageSize=${pageSize}`);
}

export function retryDream(dreamId: string) {
  return request<{ dreamId: string; taskId: string; status: string }>(`/dreams/${dreamId}/retry`, {
    method: "POST"
  });
}

export function deleteDream(dreamId: string) {
  return request<{ ok: boolean }>(`/dreams/${dreamId}`, {
    method: "DELETE"
  });
}

export function getDreamDashboard() {
  return request<DreamDashboard>("/dreams/dashboard");
}
