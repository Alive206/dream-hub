import { FormEvent, useState } from "react";
import { useNavigate } from "react-router-dom";

import { createDream } from "../api/client";

export default function DreamSubmitPage() {
  const navigate = useNavigate();
  const [title, setTitle] = useState("");
  const [content, setContent] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  async function onSubmit(event: FormEvent) {
    event.preventDefault();
    setLoading(true);
    setError("");
    try {
      const result = await createDream({ title, content });
      navigate(`/result/${result.dreamId}`);
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setLoading(false);
    }
  }

  return (
    <section>
      <h2>Submit Dream</h2>
      <form onSubmit={onSubmit}>
        <label>
          Title
          <input value={title} onChange={(e) => setTitle(e.target.value)} placeholder="optional title" />
        </label>
        <label>
          Content
          <textarea value={content} onChange={(e) => setContent(e.target.value)} required />
        </label>
        <button type="submit" disabled={loading}>{loading ? "Submitting..." : "Generate Insight"}</button>
      </form>
      {error && <p className="error">{error}</p>}
    </section>
  );
}
