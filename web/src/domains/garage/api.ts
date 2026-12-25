import { api, save, withParams, type Query } from '../../shared/api';
import type { AnswerInput, DoneReply, Found, BookingInput, BookingList, BookingRow, AssignInput, GarageCustomerDetail, GarageCustomerInput, GarageCustomerRow, GarageDeliverInput, GarageDocument, GarageOverview, GarageReasonInput, GarageReceipt, GarageReceiptInput, GarageReceiptList, GarageReport, HandInput, IDReply, JobInput, JobList, JobRow, JobView, KitInput, KitView, Need, PartDetail, PartInput, PartRow, PayInput, PlanView, PurchaseDraft, PurchaseInput, RemindInput, Service, ServiceInput, TickInput, VehicleDetail, VehicleInput, VehicleRow, WhenInput } from '../../shared/types.gen';

type Params = Record<string, string | number | undefined | null | false>;
export const overview: Query<GarageOverview> = '/api/garage/overview';
export const board: Query<JobRow[]> = '/api/board';
export const plan = (from: string) => withParams<PlanView>('/api/plan', { from, days: 7 });
export const report = (from?: string, to?: string) => withParams<GarageReport>('/api/report', { from, to });
export const search = (q: string): Query<Found> => '/api/search?q=' + encodeURIComponent(q);

export const jobs = (params: Params) => withParams<JobList>('/api/jobs', params);
export const jobsCsv = (params: Params) => withParams<string>('/api/jobs.csv', params);
export const job = (id: string): Query<JobView> => '/api/jobs/' + id;
export const saveJob = (id: string | undefined, data: JobInput) => save<JobView>('/api/jobs', id, data);
/** What can happen to a job, and what each step is told. */
export interface Steps { start: WhenInput; answer: AnswerInput; issue: HandInput; return: HandInput; ready: WhenInput; deliver: GarageDeliverInput; cancel: GarageReasonInput; rework: WhenInput; reopen: WhenInput; assign: AssignInput; tick: TickInput }
export const step = <K extends keyof Steps>(id: string, name: K, data: Steps[K]) => api<JobView>(`/api/jobs/${id}/${name}`, 'POST', data);

export const vehicles: Query<VehicleRow[]> = '/api/vehicles';
export const vehicle = (id: string): Query<VehicleDetail> => '/api/vehicles/' + id;
export const saveVehicle = (id: string | undefined, data: VehicleInput) => save<IDReply>('/api/vehicles', id, data);
export const reminders: Query<VehicleRow[]> = '/api/reminders';
export const remind = (id: string, data: RemindInput) => api<DoneReply>(`/api/vehicles/${id}/remind`, 'POST', data);

export const customers: Query<GarageCustomerRow[]> = '/api/customers';
export const customer = (id: string): Query<GarageCustomerDetail> => '/api/customers/' + id;
export const saveCustomer = (id: string | undefined, data: GarageCustomerInput) => save<IDReply>('/api/customers', id, data);
export const collectDebt = (id: string, data: PayInput) => api<GarageCustomerDetail>(`/api/customers/${id}/collect`, 'POST', data);
export const receipts = (params: Params) => withParams<GarageReceiptList>('/api/receipts', params);
export const saveReceipt = (data: GarageReceiptInput) => api<GarageReceipt>('/api/receipts', 'POST', data);
export const cancelReceipt = (id: string) => api<DoneReply>(`/api/receipts/${id}/cancel`, 'POST', {});

export const parts = (params: Params = {}) => withParams<PartRow[]>('/api/parts', params);
export const partsCsv = (warehouse: string) => withParams<string>('/api/parts.csv', { warehouse });
export const part = (id: string): Query<PartDetail> => '/api/items/' + id;
export const savePart = (id: string | undefined, data: PartInput) => save<IDReply>('/api/items', id, data);
export const needs: Query<Need[]> = '/api/needs';
export const needsCsv: Query<string> = '/api/needs.csv';
export const orderNeeds = (data: PurchaseInput) => api<PurchaseDraft[]>('/api/needs/order', 'POST', data);

export const services: Query<Service[]> = '/api/services';
export const saveService = (id: string | undefined, data: ServiceInput) => save<IDReply>('/api/services', id, data);
export const kits: Query<KitView[]> = '/api/kits';
export const saveKit = (id: string | undefined, data: KitInput) => save<IDReply>('/api/kits', id, data);
export const stockDocument = (id: string): Query<GarageDocument> => '/api/documents/' + id;

export const bookings: Query<BookingList> = '/api/bookings';
export const booking = (id: string): Query<BookingRow> => '/api/bookings/' + id;
export const saveBooking = (id: string | undefined, data: BookingInput) => save<IDReply>('/api/bookings', id, data);
export const bookingStep = (id: string, step: 'confirm' | 'miss') => api<BookingRow>(`/api/bookings/${id}/${step}`, 'POST', {});
export const cancelBooking = (id: string, data: GarageReasonInput) => api<BookingRow>(`/api/bookings/${id}/cancel`, 'POST', data);
/** The vehicle is here: the answer is the id of the job it became. */
export const receiveBooking = (id: string) => api<IDReply>(`/api/bookings/${id}/receive`, 'POST', {});
