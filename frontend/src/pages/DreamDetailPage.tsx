import { useEffect, useState } from "react";
import { useParams } from "react-router-dom";

import { getDreamDetail, type DreamDetail } from "../api/client";

export default function DreamDetailPage() {
  const { dreamId = "" } = useParams();
  const [detail, setDetail] = useState<DreamDetail | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!dreamId) return;
    getDreamDetail(dreamId)
      .then(setDetail)
      .catch((err) => setError((err as Error).message));
  }, [dreamId]);

  if (!detail) {
    return <p>{error || "Loading..."}</p>;
  }

  return (
    <section>
      <h2>{detail.title || "Untitled Dream"}</h2>
      <p>{detail.content}</p>
      <p>Status: {detail.status}</p>
      {detail.imageUrl && <img src={detail.imageUrl} alt="dream" className="dream-image" />}
      <h3>Analysis</h3>
      <p>{detail.analysis.summary}</p>
      <p>{detail.analysis.advice}</p>
    </section>
  );
}
