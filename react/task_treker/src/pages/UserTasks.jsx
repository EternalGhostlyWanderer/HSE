import { useState } from 'react';
import { Link, useOutletContext, useSearchParams } from 'react-router';
import {
  STATUSES,
  STATUS_LABELS,
  errorMessage,
  useAddTaskMutation,
  useDeleteTaskMutation,
  useGetTasksQuery,
  useUpdateTaskMutation,
} from '../features/tasks/tasksApi';
import { Empty, ErrorBox, Loading } from '../components/Status';
import StatusBadge from '../components/StatusBadge';

const FILTERS = ['all', ...STATUSES];

function NewTaskForm({ userId }) {
  const [title, setTitle] = useState('');
  const [status, setStatus] = useState('todo');
  const [touched, setTouched] = useState(false);
  const [addTask, { isLoading, error, reset }] = useAddTaskMutation();
  const invalid = title.trim() === '';

  const submit = async (e) => {
    e.preventDefault();
    setTouched(true);
    if (invalid) return;
    try {
      await addTask({ userId, title: title.trim(), status }).unwrap();
      setTitle('');
      setStatus('todo');
      setTouched(false);
    } catch {
      // значения формы сохраняются
    }
  };

  return (
    <form className="card form" onSubmit={submit} noValidate>
      <h2>Новая задача</h2>
      <div className="form__row">
        <label className="field">
          <span>Название</span>
          <input
            value={title}
            onChange={(e) => {
              setTitle(e.target.value);
              reset();
            }}
            aria-invalid={touched && invalid}
            placeholder="Что нужно сделать?"
          />
        </label>
        <label className="field">
          <span>Статус</span>
          <select value={status} onChange={(e) => setStatus(e.target.value)}>
            {STATUSES.map((s) => (
              <option key={s} value={s}>
                {STATUS_LABELS[s]}
              </option>
            ))}
          </select>
        </label>
        <button className="btn btn--primary" disabled={isLoading}>
          {isLoading ? 'Создаём…' : 'Создать'}
        </button>
      </div>
      {touched && invalid && <p className="field-error">Введите название задачи</p>}
      {error && <ErrorBox message={`Задача не создана: ${errorMessage(error)}`} />}
    </form>
  );
}

function TaskRow({ task }) {
  const [updateTask, upd] = useUpdateTaskMutation();
  const [deleteTask, del] = useDeleteTaskMutation();
  const busy = upd.isLoading || del.isLoading;
  const error = upd.error ?? del.error;

  return (
    <li className="list__item task">
      <div className="task__main">
        <Link to={`/tasks/${task.id}`} className="list__title">
          {task.title}
        </Link>
        <StatusBadge status={task.status} />
        {error && <span className="field-error">{errorMessage(error)}</span>}
      </div>
      <div className="task__actions">
        <select
          aria-label={`Статус задачи «${task.title}»`}
          value={task.status}
          disabled={busy}
          onChange={(e) => updateTask({ id: task.id, status: e.target.value })}
        >
          {STATUSES.map((s) => (
            <option key={s} value={s}>
              {STATUS_LABELS[s]}
            </option>
          ))}
        </select>
        <button
          type="button"
          className="btn btn--danger"
          disabled={busy}
          aria-label={`Удалить задачу «${task.title}»`}
          onClick={() => deleteTask(task.id)}
        >
          {del.isLoading ? '…' : 'Удалить'}
        </button>
      </div>
    </li>
  );
}

export default function UserTasks() {
  const { user } = useOutletContext();
  const [params, setParams] = useSearchParams();
  const raw = params.get('status');
  const status = STATUSES.includes(raw) ? raw : 'all';

  const { currentData: tasks, isLoading, isFetching, isError, error, refetch } = useGetTasksQuery({
    userId: user.id,
    status: status === 'all' ? undefined : status,
  });

  const setFilter = (value) =>
    setParams((previous) => {
      const next = new URLSearchParams(previous);
      if (value === 'all') next.delete('status');
      else next.set('status', value);
      return next;
    });

  return (
    <div className="stack">
      <NewTaskForm userId={user.id} />

      <div className="toolbar">
        <div className="filters" role="group" aria-label="Фильтр по статусу">
          {FILTERS.map((f) => (
            <button
              key={f}
              type="button"
              className={`btn btn--chip${status === f ? ' is-active' : ''}`}
              aria-pressed={status === f}
              onClick={() => setFilter(f)}
            >
              {f === 'all' ? 'Все' : STATUS_LABELS[f]}
            </button>
          ))}
        </div>
        <div className="toolbar__right">
          {isFetching && !isLoading && tasks && <span className="muted">Обновление…</span>}
          <button type="button" className="btn" onClick={refetch} disabled={isFetching}>
            ⟳ Обновить
          </button>
        </div>
      </div>

      {isError && <ErrorBox message={`Не удалось загрузить задачи: ${errorMessage(error)}`} onRetry={refetch} />}
      {!tasks && isFetching && <Loading>Загрузка задач…</Loading>}
      {tasks &&
        (tasks.length ? (
          <ul className="list">
            {tasks.map((t) => (
              <TaskRow key={t.id} task={t} />
            ))}
          </ul>
        ) : (
          <Empty>{status === 'all' ? 'У участника пока нет задач.' : `Нет задач со статусом «${STATUS_LABELS[status]}».`}</Empty>
        ))}
    </div>
  );
}
