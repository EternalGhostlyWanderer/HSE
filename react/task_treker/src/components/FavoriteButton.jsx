import { useDispatch, useSelector } from 'react-redux';
import { favoriteAdded, favoriteRemoved, selectIsFavorite } from '../features/ui/uiSlice';

export default function FavoriteButton({ userId, name }) {
  const dispatch = useDispatch();
  const isFavorite = useSelector((state) => selectIsFavorite(state, userId));
  const toggle = () => dispatch(isFavorite ? favoriteRemoved(userId) : favoriteAdded(userId));
  return (
    <button
      type="button"
      className={`btn btn--fav${isFavorite ? ' is-active' : ''}`}
      aria-pressed={isFavorite}
      aria-label={isFavorite ? `Убрать ${name} из избранного` : `Добавить ${name} в избранное`}
      onClick={toggle}
    >
      {isFavorite ? '★ В избранном' : '☆ В избранное'}
    </button>
  );
}
