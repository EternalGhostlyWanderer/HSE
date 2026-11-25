import { useCallback, useEffect, useState } from 'react';

export function useFetchJson(url) {
  const [state, setState] = useState({ data: undefined, error: null, loading: true, status: null });
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    setState({ data: undefined, error: null, loading: true, status: null });
    fetch(url, { signal: controller.signal })
      .then(async (res) => {
        if (!res.ok) {
          const body = await res.json().catch(() => ({}));
          setState({ data: undefined, error: body.message ?? `HTTP ${res.status}`, loading: false, status: res.status });
          return;
        }
        setState({ data: await res.json(), error: null, loading: false, status: res.status });
      })
      .catch((error) => {
        if (error.name === 'AbortError') return;
        setState({ data: undefined, error: 'Сервер недоступен. Проверьте, что API запущен.', loading: false, status: null });
      });
    return () => controller.abort();
  }, [url, attempt]);

  const reload = useCallback(() => setAttempt((n) => n + 1), []);
  return { ...state, reload };
}
