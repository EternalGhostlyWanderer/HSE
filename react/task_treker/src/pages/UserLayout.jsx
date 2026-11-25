import { NavLink, Outlet, useParams } from 'react-router';
import { useSelector } from 'react-redux';
import { useUsers } from '../features/users/useUsers';
import { selectUserById } from '../features/users/usersSlice';
import FavoriteButton from '../components/FavoriteButton';
import { ErrorBox, Loading } from '../components/Status';
import NotFound from './NotFound';

export default function UserLayout() {
  const { userId } = useParams();
  const { status, error, retry } = useUsers();
  const user = useSelector((state) => selectUserById(state, userId));

  if (!user) {
    if (status === 'failed') return <ErrorBox message={`Не удалось загрузить команду: ${error}`} onRetry={retry} />;
    if (status === 'succeeded') return <NotFound title="Участник не найден" text={`Участника с ID «${userId}» нет.`} />;
    return <Loading>Загрузка участника…</Loading>;
  }

  return (
    <section>
      <div className="profile-head">
        <div>
          <h1>{user.name}</h1>
          <a className="muted" href={`mailto:${user.email}`}>
            {user.email}
          </a>
        </div>
        <FavoriteButton userId={user.id} name={user.name} />
      </div>
      <nav className="tabs">
        <NavLink to="" end>
          Профиль
        </NavLink>
        <NavLink to="tasks">Задачи</NavLink>
      </nav>
      <Outlet context={{ user }} />
    </section>
  );
}
