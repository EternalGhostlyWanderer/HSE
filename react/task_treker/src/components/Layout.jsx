import { NavLink, Outlet } from 'react-router';
import { useSelector } from 'react-redux';
import { selectFavoritesCount } from '../features/ui/uiSlice';

export default function Layout() {
  const favoritesCount = useSelector(selectFavoritesCount);
  return (
    <>
      <header className="header">
        <div className="container header__inner">
          <span className="logo">✅ Трекер задач</span>
          <nav className="nav">
            <NavLink to="/users">Участники</NavLink>
            <NavLink to="/favorites">
              Избранное <span className="counter" aria-label={`в избранном: ${favoritesCount}`}>{favoritesCount}</span>
            </NavLink>
          </nav>
        </div>
      </header>
      <main className="container main">
        <Outlet />
      </main>
    </>
  );
}
