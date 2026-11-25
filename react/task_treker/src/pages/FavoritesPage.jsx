import { useSelector } from 'react-redux';
import { Link } from 'react-router';
import { useUsers } from '../features/users/useUsers';
import { selectFavoriteUsers } from '../features/ui/uiSlice';
import UserList from '../components/UserList';
import { Empty, ErrorBox, Loading } from '../components/Status';

export default function FavoritesPage() {
  const { status, error, retry } = useUsers();
  const favorites = useSelector(selectFavoriteUsers);
  return (
    <section>
      <h1>Избранные участники</h1>
      {status === 'failed' && <ErrorBox message={`Не удалось загрузить команду: ${error}`} onRetry={retry} />}
      {status === 'loading' && <Loading />}
      {status === 'succeeded' &&
        (favorites.length ? (
          <UserList users={favorites} />
        ) : (
          <Empty>
            Избранных пока нет. Отметьте участников на странице <Link to="/users">команды</Link>.
          </Empty>
        ))}
    </section>
  );
}
