import { useUsers } from '../features/users/useUsers';
import UserList from '../components/UserList';
import { Empty, ErrorBox, Loading } from '../components/Status';

export default function UsersPage() {
  const { items, status, error, retry } = useUsers();
  return (
    <section>
      <h1>Участники команды</h1>
      {status === 'failed' && <ErrorBox message={`Не удалось загрузить команду: ${error}`} onRetry={retry} />}
      {status === 'loading' && <Loading>Загрузка команды…</Loading>}
      {status === 'succeeded' && (items.length ? <UserList users={items} /> : <Empty>В команде пока никого нет.</Empty>)}
    </section>
  );
}
