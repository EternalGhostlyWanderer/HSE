import { Link } from 'react-router';

export default function NotFound({ title = 'Страница не найдена', text = 'Такого адреса нет.' }) {
  return (
    <section className="not-found">
      <p className="not-found__code">404</p>
      <h1>{title}</h1>
      <p className="muted">{text}</p>
      <Link to="/users" className="btn">
        К списку участников
      </Link>
    </section>
  );
}
