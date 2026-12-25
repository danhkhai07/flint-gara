// What customers without an account may ask.
import { api, type Query } from '../../shared/api';
import type { BookInput, BookingDay, BookingPage, BookingMove, MyBooking } from '../../shared/types.gen';

export const bookingPage: Query<BookingPage> = '/api/booking';
export const freeDays = (type: string, kinds: string[]): Query<BookingDay[]> => '/api/booking/days?' + new URLSearchParams([['type', type], ...kinds.map((k) => ['kind', k])]);
export const book = (data: BookInput) => api<MyBooking>('/api/booking', 'POST', data);
const own = (code: string) => '/api/booking/' + encodeURIComponent(code);
export const myBooking = (code: string): Query<MyBooking> => own(code);
export const myFreeDays = (code: string): Query<BookingDay[]> => own(code) + '/days';
export const moveMine = (code: string, data: BookingMove) => api<MyBooking>(own(code) + '/move', 'POST', data);
export const cancelMine = (code: string) => api<MyBooking>(own(code) + '/cancel', 'POST', {});
