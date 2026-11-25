import { Link, useOutletContext } from 'react-router';
import { STATUSES, STATUS_LABELS, errorMessage, useGetTasksQuery } from '../features/tasks/tasksApi';
import { ErrorBox, Loading } from '../components/Status';

export default function UserProfile() {
  const { user } = useOutletContext();
  const { data: tasks, isLoading, isError, error, refetch } = useGetTasksQuery({ userId: user.id });

  return (
    <div className="card">
      <dl className="props">
        <dt>ID</dt>
        <dd>{user.id}</dd>
        <dt>Имя</dt>
        <dd>{user.name}</dd>
        <dt>Email</dt>
        <dd>{user.email}</dd>
      </dl>
      <h2>Задачи</h2>
      {isLoading && <Loading />}
      {isError && <ErrorBox message={errorMessage(error)} onRetry={refetch} />}
      {tasks && (
        <ul className="stats">
          {STATUSES.map((s) => (
            <li key={s}>
              <Link to={`tasks?status=${s}`}>
                {STATUS_LABELS[s]}: <b>{tasks.filter((t) => t.status === s).length}</b>
              </Link>
            </li>
          ))}
          <li>
            <Link to="tasks">
              Всего: <b>{tasks.length}</b>
            </Link>
          </li>
        </ul>
      )}
    </div>
  );
}
