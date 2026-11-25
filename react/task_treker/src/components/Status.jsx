export function Loading({ children = 'Загрузка…' }) {
  return (
    <p className="loading" role="status">
      <span className="spinner" aria-hidden /> {children}
    </p>
  );
}

export function ErrorBox({ message, onRetry }) {
  return (
    <div className="error" role="alert">
      <span>⚠️ {message}</span>
      {onRetry && (
        <button type="button" className="btn" onClick={onRetry}>
          Повторить
        </button>
      )}
    </div>
  );
}

export function Empty({ children }) {
  return <p className="empty">{children}</p>;
}
