import { useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router';
import { useSelector } from 'react-redux';
import {
  STATUSES,
  STATUS_LABELS,
  errorMessage,
  useDeleteTaskMutation,
  useGetTaskQuery,
  useUpdateTaskMutation,
} from '../features/tasks/tasksApi';
import { useUsers } from '../features/users/useUsers';
import { selectUserById } from '../features/users/usersSlice';
import { ErrorBox, Loading } from '../components/Status';
import StatusBadge from '../components/StatusBadge';
import NotFound from './NotFound';

function TaskEditor({ task }) {
  const navigate = useNavigate();
  const user = useSelector((state) => selectUserById(state, task.userId));
  const [title, setTitle] = useState(task.title);
  const [status, setStatus] = useState(task.status);
  const [touched, setTouched] = useState(false);
  const [saved, setSaved] = useState(false);
  const [updateTask, upd] = useUpdateTaskMutation();
  const [deleteTask, del] = useDeleteTaskMutation();
  const invalid = title.trim() === '';
  const tasksUrl = `/users/${task.userId}/tasks`;

  const save = async (e) => {
    e.preventDefault();
    setTouched(true);
    setSaved(false);
    if (invalid) return;
    try {
      await updateTask({ id: task.id, title: title.trim(), status }).unwrap();
      setSaved(true);
    } catch {
      // введённые значения остаются
    }
  };

  const remove = async () => {
    if (!window.confirm(`Удалить задачу «${task.title}»?`)) return;
    try {
      await deleteTask(task.id).unwrap();
      navigate(tasksUrl, { replace: true });
    } catch {
      // ошибка показывается ниже
    }
  };

  return (
    <section className="stack">
      <Link to={tasksUrl}>← Задачи {user ? user.name : 'участника'}</Link>
      <div className="profile-head">
        <h1>{task.title}</h1>
        <StatusBadge status={task.status} />
      </div>

      <form className="card form" onSubmit={save} noValidate>
        <label className="field">
          <span>Название</span>
          <input
            value={title}
            onChange={(e) => {
              setTitle(e.target.value);
              setSaved(false);
            }}
            aria-invalid={touched && invalid}
          />
        </label>
        {touched && invalid && <p className="field-error">Название не может быть пустым</p>}
        <label className="field">
          <span>Статус</span>
          <select
            value={status}
            onChange={(e) => {
              setStatus(e.target.value);
              setSaved(false);
            }}
          >
            {STATUSES.map((s) => (
              <option key={s} value={s}>
                {STATUS_LABELS[s]}
              </option>
            ))}
          </select>
        </label>
        <div className="form__actions">
          <button className="btn btn--primary" disabled={upd.isLoading || del.isLoading}>
            {upd.isLoading ? 'Сохраняем…' : 'Сохранить'}
          </button>
          <button type="button" className="btn btn--danger" onClick={remove} disabled={upd.isLoading || del.isLoading}>
            {del.isLoading ? 'Удаляем…' : 'Удалить'}
          </button>
          {saved && (
            <span className="success" role="status">
              Сохранено ✓
            </span>
          )}
        </div>
        {upd.error && <ErrorBox message={`Не сохранено: ${errorMessage(upd.error)}`} />}
        {del.error && <ErrorBox message={`Не удалено: ${errorMessage(del.error)}`} />}
      </form>
    </section>
  );
}

export default function TaskPage() {
  const { taskId } = useParams();
  useUsers();
  const { data: task, isLoading, isError, error, refetch } = useGetTaskQuery(taskId);

  if (isLoading) return <Loading>Загрузка задачи…</Loading>;
  if (isError && error?.status === 404)
    return <NotFound title="Задача не найдена" text={`Задачи с ID «${taskId}» нет.`} />;
  if (isError && !task) return <ErrorBox message={errorMessage(error)} onRetry={refetch} />;
  if (!task) return null;
  return <TaskEditor key={task.id} task={task} />;
}
