import { useEffect } from 'react';
import '@fontsource/be-vietnam-pro/400.css';
import '@fontsource/be-vietnam-pro/500.css';
import '@fontsource/be-vietnam-pro/600.css';
import '@fontsource/be-vietnam-pro/700.css';
import '@fontsource/barlow-condensed/700.css';
import './css/base.css';
import './css/garage.css';
import './css/motion.css';
import './css/booking.css';
import BookPage from '../../domains/garage/BookPage';
import { bookingPage } from '../../domains/garage/public';
import { DRAWINGS } from '../../domains/garage/drawings';
import { setDrawings } from '../../kit/icons';
import { useApi } from '../../shared/api';
import { setAccent } from './accent';

setDrawings(DRAWINGS);
/** The page behind the link that a garage gives its customers. Nobody signs in here. */
export default function Booking() {
  const { data, error, reload } = useApi(bookingPage);
  useEffect(() => { if (data) { setAccent(data.accent); document.title = 'Đặt lịch, ' + data.name; } }, [data]);
  if (error && !data) return <div className="empty crash" role="alert"><p>{error}</p><div><button type="button" className="button primary" onClick={reload}>Thử lại</button></div></div>;
  return data ? <BookPage garage={data} /> : <p className="empty">Đang mở…</p>;
}
