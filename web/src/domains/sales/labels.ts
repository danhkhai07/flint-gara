import type { Payment, Stage } from '../../shared/types.gen';

export type DocKind = 'order' | 'quote';
type Labels<K extends string> = Partial<Record<K, string>>;
export const ORDER_STAGES: Labels<Stage> = { draft: 'Nháp', confirmed: 'Chờ xuất kho', partial: 'Xuất một phần', delivered: 'Đã giao đủ', cancelled: 'Đã hủy' };
export const QUOTE_STAGES: Labels<Stage> = { draft: 'Nháp', sent: 'Đã gửi', accepted: 'Đã thành đơn', expired: 'Hết hạn', rejected: 'Khách từ chối' };
export const STAGES = { order: ORDER_STAGES, quote: QUOTE_STAGES };
/** Without the pages of orders a quote ends when the customer agrees. */
export const stageName = (kind: DocKind, stage: Stage, orders: boolean) => kind === 'quote' && stage === 'accepted' && !orders ? 'Khách đồng ý' : STAGES[kind][stage];
export const PAYMENT: Record<Payment, string> = { unpaid: 'Chưa thu', partial: 'Thu một phần', paid: 'Đã thu đủ' };
export const PICKING: Record<string, string> = { picking: 'Đang nhặt', picked: 'Đã nhặt đủ' };
export const TONES: Record<Stage | Payment, string> = { draft: 'gray', confirmed: 'blue', partial: 'amber', delivered: 'green', cancelled: 'red', sent: 'blue', accepted: 'green', expired: 'amber', rejected: 'red', unpaid: 'red', paid: 'green' };
