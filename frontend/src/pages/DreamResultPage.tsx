import { useEffect, useState } from "react";
import { Link, useParams } from "react-router-dom";

import { getDreamDetail, getDreamStatus, retryDream, type DreamDetail, type DreamStatus } from "../api/client";

export default function DreamResultPage() {
  const { dreamId = "" } = useParams();
  const [status, setStatus] = useState<DreamStatus | null>(null);
  const [detail, setDetail] = useState<DreamDetail | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!dreamId) return;
    getDreamStatus(dreamId)
      .then(setStatus)
      .catch((err) => setError((err as Error).message));

    getDreamDetail(dreamId)
      .then(setDetail)
      .catch((err) => setError((err as Error).message));
  }, [dreamId]);

  async function onRetry() {
    if (!dreamId) return;
    await retryDream(dreamId);
    const [nextStatus, nextDetail] = await Promise.all([getDreamStatus(dreamId), getDreamDetail(dreamId)]);
    setStatus(nextStatus);
    setDetail(nextDetail);
  }

  return (
    <section>
      <h2>Dream Result</h2>
      {status && <p>Status: {status.status}</p>}
      {detail && (
        <article>
          <h3>{detail.title || "Untitled dream"}</h3>
          <p>{detail.content}</p>
          {detail.imageUrl && <img src={detail.imageUrl} alt="Dream visual" className="dream-image" />}
          <h4>Analysis</h4>
          <p>{detail.analysis.summary}</p>
        </article>
      )}
      <button onClick={onRetry}>Retry</button>
      <p><Link to="/history">Go to history</Link></p>
      {error && <p className="error">{error}</p>}
    </section>
  );
}
