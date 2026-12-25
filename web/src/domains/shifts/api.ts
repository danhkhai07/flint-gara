import { api, type Query } from '../../shared/api';
import type { CloseInput, MoveInput, OpenInput, ShiftsView } from '../../shared/types.gen';

export type Shift = ShiftsView;
export const myShift: Query<Shift | null> = '/api/shift';
export const shifts: Query<Shift[]> = '/api/shifts';
export const openShift = (data: OpenInput) => api<Shift>('/api/shift/open', 'POST', data);
export const moveCash = (data: MoveInput) => api<Shift>('/api/shift/move', 'POST', data);
export const closeShift = (data: CloseInput) => api<Shift>('/api/shift/close', 'POST', data);
