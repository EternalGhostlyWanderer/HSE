import { lazy, Suspense } from 'react';
import { Navigate, Route, Routes } from 'react-router';
import Layout from './components/Layout';
import { Loading } from './components/Status';
import UsersPage from './pages/UsersPage';
import UserLayout from './pages/UserLayout';
import UserProfile from './pages/UserProfile';
import UserTasks from './pages/UserTasks';
import FavoritesPage from './pages/FavoritesPage';
import NotFound from './pages/NotFound';

const TaskPage = lazy(() => import('./pages/TaskPage'));

export default function App() {
  return (
    <Routes>
      <Route element={<Layout />}>
        <Route index element={<Navigate to="/users" replace />} />
        <Route path="users" element={<UsersPage />} />
        <Route path="users/:userId" element={<UserLayout />}>
          <Route index element={<UserProfile />} />
          <Route path="tasks" element={<UserTasks />} />
        </Route>
        <Route
          path="tasks/:taskId"
          element={
            <Suspense fallback={<Loading>Загрузка страницы…</Loading>}>
              <TaskPage />
            </Suspense>
          }
        />
        <Route path="favorites" element={<FavoritesPage />} />
        <Route path="*" element={<NotFound />} />
      </Route>
    </Routes>
  );
}
