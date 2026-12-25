import { api, save, withParams, type Query } from '../../shared/api';
import type { CustomerDetail, CustomerInput, CustomerRow, DeliverInput, DocInput, DocList, DocView, IDReply, ReceiptInput, ReceiptList, SalesReceiptRow, ReturnInput, ReturnList, ReturnView, SalesOverview, Sellable, DoneReply } from '../../shared/types.gen';
import type { DocKind } from './labels';

type Params = Record<string, string | number | undefined | null | false>;
export const overview: Query<SalesOverview> = '/api/sales/overview';
export const sellable = (warehouse?: string): Query<Sellable[]> => withParams('/api/sales/stock', { warehouse });

export const customers: Query<CustomerRow[]> = '/api/customers';
export const customer = (id: string): Query<CustomerDetail> => '/api/customers/' + id;
export const saveCustomer = (id: string | undefined, data: CustomerInput) => save<IDReply>('/api/customers', id, data);

export const docs = (kind: DocKind, params: Params) => withParams<DocList>(`/api/${kind}s`, params);
export const doc = (kind: DocKind, id: string): Query<DocView> => `/api/${kind}s/${id}`;
export const order = (id: string) => doc('order', id);
/** The key makes a till that lost its connection save the bill once. */
export const saveDoc = (kind: DocKind, id: string | undefined, data: DocInput, key?: string) => api<DocView>(`/api/${kind}s${id ? '/' + id : ''}`, id ? 'PUT' : 'POST', data, key ? { key } : {});
export const deliver = (id: string, data: DeliverInput) => api<DocView>(`/api/orders/${id}/deliver`, 'POST', data);

export const receipts = (params: Params) => withParams<ReceiptList>('/api/receipts', params);
export const receipt = (id: string): Query<SalesReceiptRow> => '/api/receipts/' + id;
export const saveReceipt = (data: ReceiptInput) => api<SalesReceiptRow>('/api/receipts', 'POST', data);

export const returns = (params: Params) => withParams<ReturnList>('/api/returns', params);
export const returnView = (id: string): Query<ReturnView> => '/api/returns/' + id;
export const saveReturn = (data: ReturnInput, key?: string) => api<ReturnView>('/api/returns', 'POST', data, key ? { key } : {});
export const cancelReceipt = (id: string) => api<SalesReceiptRow>(`/api/receipts/${id}/cancel`, 'POST', {});
export const cancelReturn = (id: string) => api<ReturnView>(`/api/returns/${id}/cancel`, 'POST', {});
export type DocAction = 'send' | 'accept' | 'reopen' | 'reject' | 'convert' | 'confirm' | 'reopen' | 'cancel' | 'pick';
export const actOn = (kind: DocKind, id: string, action: DocAction, data = {}) => api<DocView>(`/api/${kind}s/${id}/${action}`, 'POST', data);
export const deleteDoc = (kind: DocKind, id: string) => api<DoneReply>(`/api/${kind}s/${id}`, 'DELETE');
export const ordersCsv = (params: Params) => withParams<string>('/api/orders.csv', params);
