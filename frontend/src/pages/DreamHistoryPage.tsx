import { useEffect, useState } from "react";
import { Link } from "react-router-dom";

import { deleteDream, listDreams, type DreamListItem } from "../api/client";

export default function DreamHistoryPage() {
  const [list, setList] = useState<DreamListItem[]>([]);
  const [error, setError] = useState("");

  async function load() {
    try {
      const result = await listDreams(1, 20);
      setList(result.list);
    } catch (err) {
      setError((err as Error).message);
    }
  }

  useEffect(() => {
    load();
  }, []);

  async function onDelete(dreamId: string) {
    await deleteDream(dreamId);
    await load();
  }

  return (
    <section>
      <h2>Dream History</h2>
      {list.length === 0 && <p>No records yet.</p>}
      <ul>
        {list.map((item) => (
          <li key={item.dreamId}>
            <Link to={`/dream/${item.dreamId}`}>{item.title || item.dreamId}</Link>
            <span> - {item.status}</span>
            <button onClick={() => onDelete(item.dreamId)}>Delete</button>
          </li>
        ))}
      </ul>
      {error && <p className="error">{error}</p>}
    </section>
  );
}
