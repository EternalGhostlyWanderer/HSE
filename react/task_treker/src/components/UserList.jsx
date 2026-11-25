import { Link } from 'react-router';
import FavoriteButton from './FavoriteButton';

export default function UserList({ users }) {
  return (
    <ul className="list">
      {users.map((u) => (
        <li key={u.id} className="list__item">
          <div>
            <Link to={`/users/${u.id}`} className="list__title">
              {u.name}
            </Link>
            <div className="muted">{u.email}</div>
          </div>
          <FavoriteButton userId={u.id} name={u.name} />
        </li>
      ))}
    </ul>
  );
}
