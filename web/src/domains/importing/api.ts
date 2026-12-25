import { api } from '../../shared/api';
import type { ImportingInput, ImportingResult } from '../../shared/types.gen';

export type ImportKind = 'items' | 'customers';
export type Imported = ImportingResult;
export const importRows = (kind: ImportKind, data: ImportingInput) => api<Imported>('/api/import/' + kind, 'POST', data);
