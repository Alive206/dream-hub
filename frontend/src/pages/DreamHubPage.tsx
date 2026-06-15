import { FormEvent, useEffect, useMemo, useState } from "react";

import {
  createDream,
  getDreamDashboard,
  getDreamDetail,
  type DreamDashboard,
  type DreamDetail
} from "../api/client";

const moodTags = ["有幻", "释慢", "静定", "清醒", "悬浮岛", "新酷"];
const dreamStyles = ["梦幻万变", "二次元", "油画风格", "水彩", "像素风"];

export default function DreamHubPage() {
  const [content, setContent] = useState("");
  const [selectedMood, setSelectedMood] = useState<string[]>(["有幻"]);
  const [selectedStyle, setSelectedStyle] = useState("梦幻万变");
  const [loading, setLoading] = useState(false);
  const [dashboard, setDashboard] = useState<DreamDashboard | null>(null);
  const [activeDetail, setActiveDetail] = useState<DreamDetail | null>(null);
  const [error, setError] = useState("");

  const canSubmit = useMemo(() => content.trim().length > 0 && !loading, [content, loading]);

  async function loadDashboard() {
    const data = await getDreamDashboard();
    setDashboard(data);
    if (data.featuredDreamId) {
      const detail = await getDreamDetail(data.featuredDreamId);
      setActiveDetail(detail);
    } else {
      setActiveDetail(null);
    }
  }

  useEffect(() => {
    loadDashboard().catch((err) => setError((err as Error).message));
  }, []);

  function toggleMood(tag: string) {
    setSelectedMood((prev) => (prev.includes(tag) ? prev.filter((item) => item !== tag) : [...prev, tag]));
  }

  async function onSubmit(event: FormEvent) {
    event.preventDefault();
    if (!canSubmit) {
      return;
    }

    setLoading(true);
    setError("");
    try {
      const created = await createDream({
        title: content.slice(0, 28),
        content,
        emotionTags: selectedMood,
        sceneTags: [selectedStyle]
      });
      const [detail] = await Promise.all([getDreamDetail(created.dreamId), loadDashboard()]);
      setActiveDetail(detail);
      setContent("");
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setLoading(false);
    }
  }

  async function onSelectArchive(dreamId: string) {
    try {
      const detail = await getDreamDetail(dreamId);
      setActiveDetail(detail);
    } catch (err) {
      setError((err as Error).message);
    }
  }

  return (
    <div className="hub-shell">
      <div className="hub-root">
        <aside className="hub-sidebar glass-card">
          <div className="brand-block">
            <h1>DreamHub</h1>
            <p>Manage Every Dream</p>
          </div>
          <nav className="hub-nav">
            {[
              ["🏠", "Home"],
              ["✦", "Create Dream"],
              ["◫", "Dream Archive"],
              ["◔", "Insights"],
              ["✎", "Dream Journal"],
              ["⚗", "Lucid Tools"],
              ["⚙", "Settings"]
            ].map(([icon, item], idx) => (
              <button key={item} className={`nav-item ${idx === 0 ? "active" : ""}`} type="button">
                <span>{icon}</span>
                <span>{item}</span>
              </button>
            ))}
          </nav>

          <div className="sidebar-user-card">
            <div className="user-avatar" aria-hidden="true">
              ✦
            </div>
            <div className="user-meta">
              <strong>Starlight</strong>
              <p>Premium</p>
              <div className="level-row">
                <span>Lv.28</span>
                <span>68%</span>
              </div>
              <div className="level-progress">
                <i />
              </div>
            </div>
          </div>
        </aside>

        <main className="hub-main">
          <header className="hub-header glass-card">
          <div>
            <h2>{dashboard?.greetingTitle ?? "Good Night, Starlight"}</h2>
            <p>{dashboard?.greetingSubtitle ?? "记录梦境，探索潜意识的无限可能"}</p>
          </div>
          <div className="header-actions">
            <button type="button">🔍</button>
            <button type="button">🔔</button>
            <button type="button">✦</button>
          </div>
          </header>

          <section className="hub-content-row">
            <article className="hub-create glass-card">
            <h3>Create Your Dream</h3>
              <p className="create-tip">描述你的梦境，探索潜意识中的无限可能</p>
            <form onSubmit={onSubmit}>
              <textarea
                value={content}
                onChange={(event) => setContent(event.target.value)}
                  placeholder="我站在一片悬浮的岛屿上，岛上有一座发光的城堡，周围是紫色的星云和流动的光带..."
                maxLength={500}
              />
              <p className="char-count">{content.length}/500</p>

              <div className="chip-block">
                <label>情绪</label>
                <div className="chip-wrap">
                  {moodTags.map((tag) => (
                    <button
                      key={tag}
                      type="button"
                      className={`chip ${selectedMood.includes(tag) ? "selected" : ""}`}
                      onClick={() => toggleMood(tag)}
                    >
                      {tag}
                    </button>
                  ))}
                </div>
              </div>

              <div className="chip-block">
                <label>选择风格</label>
                <div className="chip-wrap">
                  {dreamStyles.map((style) => (
                    <button
                      key={style}
                      type="button"
                      className={`chip ${selectedStyle === style ? "selected" : ""}`}
                      onClick={() => setSelectedStyle(style)}
                    >
                      {style}
                    </button>
                  ))}
                </div>
              </div>

                <div className="inline-fields">
                  <label>
                    图片比例
                    <select defaultValue="16:9">
                      <option>16:9</option>
                      <option>4:3</option>
                      <option>1:1</option>
                    </select>
                  </label>
                  <label>
                    生成数量
                    <select defaultValue="1 张">
                      <option>1 张</option>
                      <option>2 张</option>
                      <option>4 张</option>
                    </select>
                  </label>
                </div>

              <button className="generate-btn" type="submit" disabled={!canSubmit}>
                  {loading ? "生成中..." : "✦ 生成梦境"}
              </button>
            </form>
            </article>

            <article className="hub-result glass-card">
              <div className="card-head">
                <h3>梦境生成结果</h3>
                <span>{new Date().toLocaleString()}</span>
              </div>
              {activeDetail?.imageUrl ? (
                <img className="result-image" src={activeDetail.imageUrl} alt="Dream visual" />
              ) : (
                <div className="result-placeholder">等待梦境生成</div>
              )}
              <div className="thumb-row">
                {(dashboard?.archive ?? []).slice(0, 5).map((item) => (
                  <button key={item.dreamId} type="button" onClick={() => onSelectArchive(item.dreamId)}>
                    {item.thumbnailUrl ? (
                      <img src={item.thumbnailUrl} alt={item.title} />
                    ) : (
                      <span>{item.title.slice(0, 2)}</span>
                    )}
                  </button>
                ))}
              </div>
              <div className="result-actions">
                <button type="button">⬇ 下载</button>
                <button type="button">☆ 收藏</button>
                <button type="button">↻ 分享</button>
              </div>
              <p className="dream-summary">{activeDetail?.analysis.summary || dashboard?.featuredSummary || "暂无解析内容"}</p>
            </article>

            <article className="hub-archive glass-card">
              <div className="card-head archive-head">
                <h3>梦境档案</h3>
                <span>全部 ▾</span>
              </div>
              <div className="archive-list">
                {(dashboard?.archive ?? []).map((item) => (
                  <button key={item.dreamId} type="button" className="archive-item" onClick={() => onSelectArchive(item.dreamId)}>
                    <div className="archive-thumb">
                      {item.thumbnailUrl ? <img src={item.thumbnailUrl} alt={item.title} /> : <span>梦</span>}
                    </div>
                    <div>
                      <strong>{item.title}</strong>
                      <p>{item.createdAt}</p>
                    </div>
                  </button>
                ))}
              </div>
              <button className="archive-more" type="button">
                查看全部档案
              </button>
            </article>
          </section>

          <section className="hub-bottom-row">
            <article className="glass-card insight-card">
            <h3>梦境洞察</h3>
              <p className="insight-sub">本周你记录了 12 个梦境</p>
            <div className="metric-row">
              {(dashboard?.insightMetrics ?? []).map((metric) => (
                <div key={metric.label} className="metric-item">
                  <strong>{metric.value}</strong>
                  <span>{metric.label}</span>
                </div>
              ))}
            </div>
              <div className="bar-chart">
                {[42, 56, 38, 61, 45, 70, 58, 49].map((h, idx) => (
                  <i key={idx} style={{ height: `${h}%` }} />
                ))}
              </div>
            <div className="emotion-row">
              {(dashboard?.emotionMetrics ?? []).map((emotion) => (
                <div key={emotion.emotion} className="emotion-item">
                  <span>{emotion.emotion}</span>
                  <span>{emotion.ratio}%</span>
                </div>
              ))}
            </div>
            </article>

            <article className="glass-card suggest-card">
            <h3>梦境建议</h3>
            <p>{dashboard?.suggestion ?? "暂无建议"}</p>
              <button type="button">开启引导冥想</button>
            </article>

            <article className="glass-card tool-card">
            <h3>Lucid Tools</h3>
            {(dashboard?.tools ?? []).map((tool) => (
              <div key={tool.name} className="tool-item">
                <div>
                  <strong>{tool.name}</strong>
                  <p>{tool.description}</p>
                </div>
                <button type="button">{tool.action}</button>
              </div>
            ))}
            </article>
          </section>

          {error && <p className="hub-error">Error: {error}</p>}
        </main>
      </div>
    </div>
  );
}
