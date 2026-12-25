// Made by "make types" from the Go code. Do not edit.

/** A number as a form sends it: typed text, a number or nothing. */
export type NumberInput = number | string | null;

export type AuthMode = 'open' | 'password' | 'own' | 'host' | 'demo';

export type DocumentType = 'receipt' | 'issue' | 'transfer' | 'count' | 'supplier_return';

export type Status = 'draft' | 'completed' | 'cancelled';

export type Stage = 'draft' | 'sent' | 'accepted' | 'rejected' | 'expired' | 'confirmed' | 'partial' | 'delivered' | 'cancelled';

export type Payment = 'paid' | 'partial' | 'unpaid';

export type DeliveryStatus = 'pending' | 'handed' | 'shipping' | 'delivered' | 'failed' | 'returned' | 'cancelled';

export type JobStatus = 'received' | 'working' | 'ready' | 'delivered' | 'cancelled';

export type JobStage = 'received' | 'quote' | 'parts' | 'working' | 'ready' | 'delivered' | 'cancelled';

export type WorkKind = 'part' | 'service';

export type WorkState = 'proposed' | 'approved' | 'declined';

export type MoneyKind = 'collect' | 'refund';

export type Fit = 'yes' | 'any' | 'no' | '';

export type BookingStatus = 'waiting' | 'confirmed' | 'arrived' | 'missed' | 'cancelled';

export type DayLoad = 'quiet' | 'normal' | 'busy' | 'full';

export interface App {
  modules: string[];
  accounts: boolean;
  brand: Brand;
  labels: Labels;
  currency: Currency;
  quantityDecimals: number;
  utcOffsetMinutes: number;
  units: string[];
  numbering: Record<string, string>;
  issueReasons: Option[];
  paymentMethods: string[];
  itemFields: Option[];
  allowNegativeStock: boolean;
  company: Company;
  layout: string;
  customerGroups: Group[];
  walkInCustomer: string;
  categoryIcons: Record<string, string>;
  salespeople: string[];
  channels: string[];
  returnReasons: string[];
  failedDeliveryReason: string;
  carriers: string[];
  priceRounding: number;
  taxRates: number[];
  defaultTaxRate: number;
  defaultTermDays: number;
  quoteValidDays: number;
  quoteTerms: string;
  creditLimit: string;
  showProfit: boolean;
  warehousePages: boolean;
  saleIssueReason: string;
  transferMethod: string;
  transfer: Transfer;
  shifts: string;
  salesPages: boolean;
  pos: boolean;
  pipeline: ConfigStage[];
  sources: string[];
  lostReasons: string[];
  outcomes: string[];
  tags: string[];
  sleepDays: number;
  carePlans: CarePlan[];
  templates: Template[];
  intake: Intake;
  vehicleTypes: VehicleType[];
  makes: Make[];
  bays: string[];
  technicians: string[];
  advisers: string[];
  commission: number;
  origins: string[];
  repairIssueReason: string;
  remindDays: number;
  openFrom: number;
  openTo: number;
  deliverTerms: string;
  booking: Booking;
  demo: DemoFlags;
  roles: Option[];
  auth: Auth;
  user: Person | null;
  backups: boolean;
  staff: string[];
  people: Carer[];
  seesAll: boolean;
  version: string;
}

export interface IDReply {
  id: string;
}

export interface DoneReply {
  ok: boolean;
}

export interface ErrorReply {
  error: string;
  need?: string;
  twin?: string;
}

export interface WarehouseInput {
  code?: string;
  name: string;
  address?: string;
  active?: boolean;
}

export interface WarehouseView {
  id: string;
  code: string;
  name: string;
  address: string;
  active: boolean;
  stock_value: number;
  sku_count: number;
}

export interface ItemInput {
  code?: string;
  name: string;
  unit: string;
  category?: string;
  barcode?: string;
  cost?: NumberInput;
  price?: NumberInput;
  min_stock?: NumberInput;
  fields?: Record<string, unknown>;
  note?: string;
  active?: boolean;
}

export interface PictureInput {
  data: string;
}

export interface ItemView {
  id: string;
  code: string;
  name: string;
  unit: string;
  barcode: string;
  cost: number;
  price: number;
  min_stock: number;
  fields: Record<string, string>;
  note: string;
  active: boolean;
  category: string | null;
  on_hand: number;
  image?: string;
}

export interface ItemDetail {
  id: string;
  code: string;
  name: string;
  unit: string;
  barcode: string;
  cost: number;
  price: number;
  min_stock: number;
  fields: Record<string, string>;
  note: string;
  active: boolean;
  category: string | null;
  on_hand: number;
  image?: string;
  balances: Balance[];
  ledger: LedgerEntry[];
}

export interface StockRow {
  id: string;
  code: string;
  name: string;
  unit: string;
  cost: number;
  price: number;
  min_stock: number;
  category: string | null;
  qty: number;
  value: number;
  low: boolean;
  per_warehouse: Record<string, number>;
  image?: string;
}

export interface DocumentInput {
  type?: DocumentType;
  warehouse_id: string;
  to_warehouse_id?: string;
  supplier_id?: string;
  reason?: string;
  note?: string;
  ref?: string;
  occurred_at?: string;
  discount?: NumberInput;
  paid?: NumberInput;
  lines: LineInput[];
  complete?: boolean;
}

export interface DocumentRow {
  id: string;
  type: DocumentType;
  number: string;
  status: Status;
  reason: string;
  note: string;
  ref: string;
  occurred_at: string;
  total: number;
  paid: number;
  warehouse_name: string;
  to_warehouse_name: string | null;
  supplier_name: string | null;
  line_count: number;
  total_qty: number;
}

export interface DocumentView {
  id: string;
  type: DocumentType;
  number: string;
  status: Status;
  warehouse_id: string;
  to_warehouse_id: string | null;
  supplier_id: string | null;
  reason: string;
  note: string;
  ref: string;
  occurred_at: string;
  subtotal: number;
  discount: number;
  total: number;
  paid: number;
  created_at: string;
  completed_at: string | null;
  cancelled_at: string | null;
  warehouse_name: string;
  to_warehouse_name: string | null;
  supplier_name: string | null;
  supplier_code: string | null;
  lines: DocumentLine[];
}

export interface Overview {
  stock_value: number;
  stock_qty: number;
  sku_total: number;
  sku_low: number;
  sku_out: number;
  payable: number;
  drafts: number;
  flows: Flow[];
  top: TopItem[];
  low: StockRow[];
  recent: DocumentRow[];
  warehouses: WarehouseView[];
}

export interface SupplierInput {
  code?: string;
  name: string;
  contact?: string;
  phone?: string;
  email?: string;
  tax_code?: string;
  address?: string;
  note?: string;
  opening_payable?: NumberInput;
  active?: boolean;
}

export interface SupplierView {
  id: string;
  code: string;
  name: string;
  contact: string;
  phone: string;
  email: string;
  tax_code: string;
  address: string;
  note: string;
  opening_payable: number;
  active: boolean;
  created_at: string;
  payable: number;
  purchased: number;
  last_activity: string | null;
}

export interface SupplierDetail {
  id: string;
  code: string;
  name: string;
  contact: string;
  phone: string;
  email: string;
  tax_code: string;
  address: string;
  note: string;
  opening_payable: number;
  active: boolean;
  created_at: string;
  payable: number;
  purchased: number;
  last_activity: string | null;
  documents: DocumentRow[];
  payments: PaymentView[];
}

export interface PaymentInput {
  amount: NumberInput;
  method?: string;
  note?: string;
}

export interface PaymentView {
  id: string;
  supplier_id: string;
  document_id: string | null;
  amount: number;
  method: string;
  note: string;
  occurred_at: string;
  cancelled: boolean;
  number: string | null;
}

export interface CustomerInput {
  code?: string;
  name: string;
  contact?: string;
  phone?: string;
  email?: string;
  tax_code?: string;
  address?: string;
  group_id?: string;
  note?: string;
  opening_receivable?: NumberInput;
  credit_limit?: NumberInput;
  term_days?: NumberInput;
  active?: boolean;
}

export interface CustomerRow {
  id: string;
  code: string;
  name: string;
  contact: string;
  phone: string;
  email: string;
  tax_code: string;
  address: string;
  group_id: string;
  note: string;
  opening_receivable: number;
  credit_limit: number;
  term_days: number;
  active: boolean;
  created_at: string;
  group: string;
  receivable: number;
  credit: number;
  deposits: number;
  aging: Aging;
  overdue: number;
  late_days: number;
  billed: number;
  order_count: number;
  last_activity: string | null;
}

export interface CustomerDetail {
  id: string;
  code: string;
  name: string;
  contact: string;
  phone: string;
  email: string;
  tax_code: string;
  address: string;
  group_id: string;
  note: string;
  opening_receivable: number;
  credit_limit: number;
  term_days: number;
  active: boolean;
  created_at: string;
  group: string;
  receivable: number;
  credit: number;
  deposits: number;
  aging: Aging;
  overdue: number;
  late_days: number;
  billed: number;
  order_count: number;
  last_activity: string | null;
  orders: DocRow[];
  quotes: DocRow[];
  receipts: SalesReceiptRow[];
  statement: Movement[];
}

export interface DocInput {
  customer_id: string;
  warehouse_id: string;
  salesperson?: string;
  channel?: string;
  address?: string;
  note?: string;
  occurred_at?: string;
  valid_until?: string;
  expected_at?: string;
  term_days?: NumberInput;
  discount?: NumberInput;
  tax_rate?: NumberInput;
  fee?: NumberInput;
  book_id?: string;
  rev?: NumberInput;
  lines: SalesLineInput[];
  action?: string;
  delivered_at?: string;
  pay?: Pay[];
  ship?: DeliveryInput;
}

export interface DocList {
  stages: Record<string, number>;
  count: number;
  total: number;
  outstanding: number;
  rows: DocRow[];
}

export interface DocView {
  id: string;
  kind: string;
  number: string;
  status: string;
  customer_id: string;
  warehouse_id: string | null;
  quote_id: string | null;
  salesperson: string;
  channel: string;
  address: string;
  note: string;
  occurred_at: string;
  valid_until: string;
  expected_at: string;
  term_days: number;
  subtotal: number;
  discount: number;
  tax_rate: number;
  tax: number;
  fee: number;
  total: number;
  reason: string;
  created_at: string;
  closed_at: string | null;
  picking: string;
  book_id: string;
  rev: number;
  customer_name: string;
  customer_code: string;
  customer_phone: string;
  warehouse_name: string | null;
  stage: Stage;
  payment?: Payment;
  late_days: number;
  returned?: string;
  billed: number;
  paid: number;
  outstanding: number;
  due: string;
  remaining: number;
  revenue: number;
  cost: number;
  returned_total: number;
  net: number;
  goods: Picture[];
  line_count: number;
  customer: CustomerRow;
  lines: DocLine[];
  deliveries?: DeliveryView[];
  receipts?: Receipt[];
  returns?: ReturnRef[];
  shipments?: Shipment[];
  quote: DocRef | null;
  orders?: DocRef[];
}

export interface DeliverInput {
  warehouse_id?: string;
  occurred_at?: string;
  note?: string;
  lines?: QtyInput[];
}

export interface ReasonInput {
  reason?: string;
}

export interface PickInput {
  state: string;
}

export interface ReturnInput {
  order_id: string;
  warehouse_id?: string;
  reason: string;
  note?: string;
  deduction?: NumberInput;
  deduction_note?: string;
  salesperson?: string;
  occurred_at?: string;
  lines: QtyInput[];
  refund?: RefundInput;
}

export interface ReturnList {
  count: number;
  total: number;
  pending: number;
  rows: ReturnRow[];
}

export interface ReturnView {
  id: string;
  number: string;
  order_id: string;
  warehouse_id: string;
  reason: string;
  note: string;
  goods: number;
  tax: number;
  deduction: number;
  deduction_note: string;
  total: number;
  debt_offset: number;
  salesperson: string;
  occurred_at: string;
  cancelled: boolean;
  created_at: string;
  order_number: string;
  customer_id: string;
  customer_name: string;
  customer_code: string;
  customer_phone: string;
  warehouse_name: string;
  refunded: number;
  qty: number;
  pending: number;
  lines: ReturnLineView[];
  receipts: Receipt[];
}

export interface ReceiptInput {
  kind?: string;
  customer_id: string;
  order_id?: string;
  return_id?: string;
  amount: NumberInput;
  method?: string;
  note?: string;
  occurred_at?: string;
}

export interface ReceiptList {
  count: number;
  collected: number;
  refunded: number;
  rows: SalesReceiptRow[];
}

export interface Sellable {
  id: string;
  code: string;
  name: string;
  unit: string;
  cost: number;
  price: number;
  min_stock: number;
  category: string | null;
  qty: number;
  value: number;
  low: boolean;
  per_warehouse: Record<string, number>;
  barcode: string;
  image: string;
  sold: number;
  reserved: number;
  available: number;
}

export interface SalesItemDetail {
  id: string;
  code: string;
  name: string;
  unit: string;
  barcode: string;
  cost: number;
  price: number;
  min_stock: number;
  fields: Record<string, string>;
  note: string;
  active: boolean;
  category: string | null;
  on_hand: number;
  image?: string;
  balances: unknown;
  ledger: SalesLedgerEntry[];
}

export interface SalesDocumentView {
  id: string;
  type: DocumentType;
  number: string;
  status: Status;
  warehouse_id: string;
  to_warehouse_id: string | null;
  supplier_id: string | null;
  reason: string;
  note: string;
  ref: string;
  occurred_at: string;
  subtotal: number;
  discount: number;
  total: number;
  paid: number;
  created_at: string;
  completed_at: string | null;
  cancelled_at: string | null;
  warehouse_name: string;
  to_warehouse_name: string | null;
  supplier_name: string | null;
  supplier_code: string | null;
  lines: DocumentLine[];
  order: DocRef | null;
}

export interface SalesOverview {
  unused: boolean;
  has_items: boolean;
  revenue: number;
  profit: number;
  revenue_before: number;
  collected: number;
  receivable: number;
  overdue: number;
  to_deliver: DocRow[];
  shipping: Shipment[];
  open_quotes: number;
  open_quotes_value: number;
  flows: DayFlow[];
  late: LateCustomer[];
  top_customers: TopCustomer[];
  top_items: SalesTopItem[];
  recent: DocRow[];
  today: string;
}

export interface DeliveryInput {
  order_id?: string;
  recipient: string;
  phone: string;
  address: string;
  carrier?: string;
  tracking?: string;
  packages?: NumberInput;
  cost?: NumberInput;
  cod?: NumberInput;
  note?: string;
  occurred_at?: string;
}

export interface Shipment {
  id: string;
  number: string;
  order_id: string;
  document_id: string | null;
  status: DeliveryStatus;
  recipient: string;
  phone: string;
  address: string;
  carrier: string;
  tracking: string;
  packages: number;
  cost: number;
  cod: number;
  note: string;
  receipt_id: string | null;
  return_id: string | null;
  history: Step[];
  occurred_at: string;
  created_at: string;
  order_number: string;
  customer_id: string;
  customer_name: string;
  document_number: string | null;
  receipt_number: string | null;
  cod_received: number | null;
  return_number: string | null;
  next: DeliveryStatus[];
  cod_pending: number;
}

export interface ShipmentList {
  states: Record<string, number>;
  count: number;
  cod_pending: number;
  cost: number;
  rows: Shipment[];
}

export interface StatusInput {
  status: DeliveryStatus;
  note?: string;
  occurred_at?: string;
}

export interface CODInput {
  method?: string;
  occurred_at?: string;
}

export interface ShiftsView {
  id: string;
  number: string;
  user_id: string;
  user_name: string;
  opened_at: string;
  opening_cash: number;
  closed_at: string | null;
  counted_cash: number | null;
  expected_cash: number | null;
  note: string;
  methods: MethodSum[];
  collected: number;
  refunded: number;
  count: number;
  cash_in: number;
  cash_out: number;
  moves: Move[];
  expected: number;
}

export interface Me {
  user: Person | null;
  shift: ShiftsView | null;
}

export interface OpenInput {
  opening_cash?: NumberInput;
}

export interface MoveInput {
  kind: string;
  amount: NumberInput;
  reason: string;
}

export interface CloseInput {
  counted_cash: NumberInput;
  note?: string;
}

export interface ImportingInput {
  rows: Record<string, unknown>[];
  warehouse_id?: string;
  dry?: boolean;
  skip_errors?: boolean;
}

export interface ImportingResult {
  created: number;
  updated: number;
  stocked: number;
  kept_stock: number;
  errors: RowError[];
  warehouse?: string;
}

export interface UserInput {
  username?: string;
  name?: string;
  role?: string;
  active?: boolean;
  password?: string;
}

export interface UsersView {
  roles: Role[];
  permissions: Option[];
  users: AccessUser[];
}

export interface RolesInput {
  roles: RoleInput[];
}

export interface AuditView {
  rows: AccessEntry[];
  count: number;
  users: string[];
}

export interface SetupInput {
  code: string;
  shop: string;
  name: string;
  username: string;
  password: string;
}

export interface GarageCustomerInput {
  code?: string;
  name: string;
  phone?: string;
  address?: string;
  tax_code?: string;
  note?: string;
  opening_receivable?: NumberInput;
  active?: boolean;
}

export interface GarageCustomerRow {
  id: string;
  code: string;
  name: string;
  phone: string;
  address: string;
  tax_code: string;
  note: string;
  opening_receivable: number;
  active: boolean;
  created_at: string;
  opening_left: number;
  billed: number;
  paid: number;
  deposits: number;
  job_count: number;
  last_visit: string | null;
  receivable: number;
  vehicles: VehicleTag[];
}

export interface GarageCustomerDetail {
  id: string;
  code: string;
  name: string;
  phone: string;
  address: string;
  tax_code: string;
  note: string;
  opening_receivable: number;
  active: boolean;
  created_at: string;
  opening_left: number;
  billed: number;
  paid: number;
  deposits: number;
  job_count: number;
  last_visit: string | null;
  receivable: number;
  vehicles: VehicleTag[];
  jobs: JobRow[];
  receipts: ReceiptRow[];
}

export interface PayInput {
  amount: NumberInput;
  method?: string;
  note?: string;
}

export interface VehicleInput {
  plate: string;
  plate_color?: string;
  type: string;
  make?: string;
  model?: string;
  year?: NumberInput;
  color?: string;
  vin?: string;
  engine_no?: string;
  customer_id?: string;
  note?: string;
  next_date?: string;
  next_km?: NumberInput;
}

export interface VehicleRow {
  id: string;
  plate: string;
  plate_key: string;
  plate_color: string;
  type: string;
  make: string;
  model: string;
  year: number | null;
  color: string;
  vin: string;
  engine_no: string;
  customer_id: string;
  note: string;
  next_date: string;
  next_km: number;
  remind_after: string;
  remind_note: string;
  reminded_at: string | null;
  created_at: string;
  km: number;
  km_at: string | null;
  km_now: number;
  km_day: number;
  learned: boolean;
  due: string;
  due_by: string;
  due_in: number | null;
  name: string;
  customer_name: string;
  customer_phone: string;
  visits: number;
  last_visit: string | null;
  inside: boolean;
}

export interface VehicleDetail {
  id: string;
  plate: string;
  plate_key: string;
  plate_color: string;
  type: string;
  make: string;
  model: string;
  year: number | null;
  color: string;
  vin: string;
  engine_no: string;
  customer_id: string;
  note: string;
  next_date: string;
  next_km: number;
  remind_after: string;
  remind_note: string;
  reminded_at: string | null;
  created_at: string;
  km: number;
  km_at: string | null;
  km_now: number;
  km_day: number;
  learned: boolean;
  due: string;
  due_by: string;
  due_in: number | null;
  name: string;
  customer_name: string;
  customer_phone: string;
  visits: number;
  last_visit: string | null;
  inside: boolean;
  warranty: WarrantyLine[];
  advised: AdvisedLine[];
  customer_code: string;
  spent: number;
  jobs: PastJobView[];
}

export interface RemindInput {
  after?: string;
  note?: string;
}

export interface ServiceInput {
  code?: string;
  name: string;
  category?: string;
  vehicle_type?: string;
  price?: NumberInput;
  hours?: NumberInput;
  warranty_months?: NumberInput;
  note?: string;
  active?: boolean;
}

export interface Service {
  id: string;
  code: string;
  name: string;
  category: string;
  vehicle_type: string;
  price: number;
  hours: number;
  warranty_months: number;
  note: string;
  active: boolean;
}

export interface KitInput {
  name: string;
  vehicle_type?: string;
  make?: string;
  model?: string;
  next_km?: NumberInput;
  next_months?: NumberInput;
  note?: string;
  active?: boolean;
  lines: KitLineInput[];
}

export interface KitView {
  id: string;
  name: string;
  vehicle_type: string;
  make: string;
  model: string;
  next_km: number;
  next_months: number;
  note: string;
  active: boolean;
  lines: KitLine[];
  total: number;
}

export interface PartInput {
  code?: string;
  name: string;
  unit: string;
  category?: string;
  barcode?: string;
  cost?: NumberInput;
  price?: NumberInput;
  min_stock?: NumberInput;
  fields?: Record<string, unknown>;
  note?: string;
  active?: boolean;
  warranty_months?: NumberInput;
  warranty_km?: NumberInput;
  fitments?: FitmentInput[];
  shelves?: Record<string, string>;
}

export interface PartRow {
  id: string;
  code: string;
  name: string;
  unit: string;
  cost: number;
  price: number;
  min_stock: number;
  category: string | null;
  qty: number;
  value: number;
  low: boolean;
  per_warehouse: Record<string, number>;
  image?: string;
  barcode: string;
  fields: Record<string, string>;
  warranty_months: number;
  warranty_km: number;
  shelf: string;
  fits: string[];
  makes: string[];
  fit: Fit;
  reserved: number;
  available: number;
  incoming: number;
  used: number;
}

export interface PartDetail {
  id: string;
  code: string;
  name: string;
  unit: string;
  barcode: string;
  cost: number;
  price: number;
  min_stock: number;
  fields: Record<string, string>;
  note: string;
  active: boolean;
  category: string | null;
  on_hand: number;
  image?: string;
  balances: PartBalance[];
  ledger: PartMove[];
  fitments: Fitment[];
  fits: string[];
  warranty_months: number;
  warranty_km: number;
  reserved: number;
  available: number;
  incoming: number;
  waiting: PartWait[];
}

export interface Need {
  id: string;
  code: string;
  name: string;
  unit: string;
  category: string | null;
  qty: number;
  reserved: number;
  available: number;
  incoming: number;
  min_stock: number;
  used: number;
  buy: number;
  cost: number;
  supplier_id: string;
  supplier_name: string;
  bought_at: string | null;
  jobs: NeedJob[];
}

export interface PurchaseInput {
  warehouse_id?: string;
  lines: PurchaseLine[];
}

export interface PurchaseDraft {
  id: string;
  number: string;
  total: number;
  supplier_name: string;
}

export interface GarageDocument {
  id: string;
  type: DocumentType;
  number: string;
  status: Status;
  warehouse_id: string;
  to_warehouse_id: string | null;
  supplier_id: string | null;
  reason: string;
  note: string;
  ref: string;
  occurred_at: string;
  subtotal: number;
  discount: number;
  total: number;
  paid: number;
  created_at: string;
  completed_at: string | null;
  cancelled_at: string | null;
  warehouse_name: string;
  to_warehouse_name: string | null;
  supplier_name: string | null;
  supplier_code: string | null;
  lines: GarageDocumentLine[];
  job: JobLink | null;
}

export interface JobInput {
  rev?: NumberInput;
  customer_id?: string;
  vehicle_id?: string;
  new_customer?: GarageCustomerInput;
  new_vehicle?: VehicleInput;
  warehouse_id?: string;
  km?: NumberInput;
  km_ok?: boolean;
  fuel?: NumberInput;
  complaint?: string;
  condition?: string;
  diagnosis?: string;
  adviser?: string;
  technician?: string;
  bay?: string;
  note?: string;
  received_at?: string;
  promised_at?: string;
  planned_at?: string;
  tax_rate?: NumberInput;
  discount?: NumberInput;
  lines?: WorkInput[];
  start?: boolean;
}

export interface JobRow {
  id: string;
  number: string;
  status: JobStatus;
  vehicle_id: string;
  customer_id: string;
  warehouse_id: string;
  km: number;
  fuel: number;
  complaint: string;
  condition: string;
  diagnosis: string;
  adviser: string;
  technician: string;
  bay: string;
  note: string;
  received_at: string;
  promised_at: string;
  planned_at: string;
  started_at: string | null;
  ready_at: string | null;
  delivered_at: string | null;
  cancelled_at: string | null;
  reason: string;
  parts: number;
  labour: number;
  discount: number;
  tax_rate: number;
  tax: number;
  total: number;
  rev: number;
  created_at: string;
  proposed: number;
  proposed_total: number;
  approved: number;
  done: number;
  line_count: number;
  to_issue: number;
  short: number;
  short_names: string[];
  stage: JobStage;
  paid: number;
  remaining: number;
  debt: number;
  late: boolean;
  plate: string;
  plate_color: string;
  vehicle_type: string;
  make: string;
  model: string;
  year: number | null;
  vehicle_color: string;
  vehicle_name: string;
  customer_name: string;
  customer_phone: string;
  work: string[];
}

export interface JobList {
  stages: JobCounts;
  count: number;
  total: number;
  debt: number;
  rows: JobRow[];
}

export interface JobView {
  id: string;
  number: string;
  status: JobStatus;
  vehicle_id: string;
  customer_id: string;
  warehouse_id: string;
  km: number;
  fuel: number;
  complaint: string;
  condition: string;
  diagnosis: string;
  adviser: string;
  technician: string;
  bay: string;
  note: string;
  received_at: string;
  promised_at: string;
  planned_at: string;
  started_at: string | null;
  ready_at: string | null;
  delivered_at: string | null;
  cancelled_at: string | null;
  reason: string;
  parts: number;
  labour: number;
  discount: number;
  tax_rate: number;
  tax: number;
  total: number;
  rev: number;
  created_at: string;
  proposed: number;
  proposed_total: number;
  approved: number;
  done: number;
  line_count: number;
  to_issue: number;
  short: number;
  short_names: string[];
  stage: JobStage;
  paid: number;
  remaining: number;
  debt: number;
  late: boolean;
  plate: string;
  plate_color: string;
  vehicle_type: string;
  make: string;
  model: string;
  year: number | null;
  vehicle_color: string;
  vehicle_name: string;
  customer_name: string;
  customer_phone: string;
  work: string[];
  vehicle: JobVehicle;
  customer: GarageCustomerRow;
  warehouse_name: string;
  lines: LineView[];
  issues: SlipView[];
  returns: SlipView[];
  receipts: GarageReceipt[];
  cost: number;
  profit: number;
}

export interface AnswerInput {
  accept?: string[];
  decline?: string[];
  occurred_at?: string;
}

export interface HandInput {
  lines?: HandLine[];
  note?: string;
  occurred_at?: string;
}

export interface WhenInput {
  occurred_at?: string;
}

export interface GarageDeliverInput {
  occurred_at?: string;
  pay?: PayInput[];
  next_date?: string;
  next_km?: NumberInput;
}

export interface AssignInput {
  technician?: string;
  bay?: string;
  promised_at?: string;
  planned_at?: string;
}

export interface TickInput {
  line: string;
  done: boolean;
}

export interface GarageReasonInput {
  reason?: string;
}

export interface GarageReceiptInput {
  kind?: MoneyKind;
  job_id?: string;
  customer_id?: string;
  amount: NumberInput;
  method?: string;
  note?: string;
  occurred_at?: string;
}

export interface ReceiptRow {
  id: string;
  number: string;
  kind: MoneyKind;
  customer_id: string;
  job_id: string | null;
  amount: number;
  method: string;
  note: string;
  occurred_at: string;
  cancelled: boolean;
  created_at: string;
  customer_name: string;
  customer_phone: string;
  customer_address: string;
  job_number: string | null;
  plate: string | null;
  plate_color: string | null;
}

export interface GarageReceiptList {
  count: number;
  collected: number;
  refunded: number;
  rows: ReceiptRow[];
}

export interface PlanView {
  open: number;
  close: number;
  room: number;
  kinds: string[];
  now: PlanNow;
  days: PlanDay[];
  ahead: PlanAhead;
}

export interface BookingPage {
  demo: boolean;
  on: boolean;
  name: string;
  logo: string;
  accent: string;
  address: string;
  phone: string;
  note: string;
  open: number;
  close: number;
  types: BookingType[];
}

export interface BookingDay {
  day: string;
  closed: boolean;
  free: boolean;
  hours: BookingHour[];
}

export interface BookInput {
  type: string;
  plate: string;
  make?: string;
  model?: string;
  kinds?: string[];
  complaint?: string;
  name: string;
  phone: string;
  day: string;
  hour: NumberInput;
  website?: string;
}

export interface BookingMove {
  day: string;
  hour: NumberInput;
}

export interface MyBooking {
  code: string;
  status: BookingStatus;
  open: boolean;
  day: string;
  hour: string;
  starts_at: string;
  type: string;
  plate: string;
  vehicle: string;
  kinds: string[];
  complaint: string;
  name: string;
}

export interface BookingInput {
  name: string;
  phone: string;
  plate: string;
  type: string;
  make?: string;
  model?: string;
  kinds?: string[];
  complaint?: string;
  starts_at: string;
  hours?: NumberInput;
  note?: string;
}

export interface BookingList {
  today: string;
  rows: BookingRow[];
}

export interface GarageOverview {
  today: string;
  inside: number;
  stages: Record<string, number>;
  jobs: JobRow[];
  revenue: number;
  profit: number;
  parts_net: number;
  labour_net: number;
  revenue_before: number;
  done_month: number;
  cash_today: number;
  flows: GarageFlow[];
  needs: Need[];
  needs_count: number;
  needs_waiting: number;
  reminders: VehicleRow[];
  reminders_count: number;
  receivable: number;
  owing: Owing[];
  stock_value: number;
  sku: number;
  low: number;
  unused: boolean;
  has_items: boolean;
}

export interface GarageReport {
  from: string;
  to: string;
  jobs: number;
  revenue: number;
  parts_net: number;
  labour_net: number;
  cost: number;
  profit: number;
  tax: number;
  commission_pct: number;
  technicians: TechnicianLine[];
  parts: SoldPart[];
  services: SoldService[];
  makes: SoldMake[];
  warranty: number;
}

export interface Found {
  vehicles: FoundVehicle[];
  parts: FoundPart[];
  jobs: FoundJob[];
  customers: FoundCustomer[];
}

export interface BackupCopy {
  name: string;
  size: number;
  at: string;
}

export interface Brand {
  name: string;
  tagline: string;
  accent: string;
  logo: string;
}

export interface Labels {
  item: string;
  itemShort: string;
  warehouse: string;
  supplier: string;
  customer: string;
  quote: string;
  order: string;
  invoice: string;
  return: string;
  shipment: string;
  priceBook: string;
  fee: string;
  deal: string;
  task: string;
  job: string;
}

export interface Currency {
  code: string;
  symbol: string;
  decimals: number;
}

export interface Option {
  id: string;
  label: string;
}

export interface Company {
  name: string;
  address: string;
  phone: string;
  taxCode: string;
  bank: string;
}

export interface Group {
  id: string;
  label: string;
  discount: number;
}

export interface Transfer {
  bin: string;
  account: string;
  name: string;
}

export interface ConfigStage {
  id: string;
  label: string;
  chance: number;
  days: number;
  auto: string;
}

export interface CarePlan {
  id: string;
  label: string;
  when: string;
  steps: CareStep[];
}

export interface Template {
  id: string;
  label: string;
  body: string;
}

export interface Intake {
  assign: string;
  callMinutes: number;
  source: string;
}

export interface VehicleType {
  id: string;
  label: string;
  next_km: number;
  next_months: number;
}

export interface Make {
  type: string;
  name: string;
  models: string[];
}

export interface Booking {
  on: boolean;
  days: number;
  notice: number;
  atOnce: number;
  closed: number[];
  note: string;
}

export interface DemoFlags {
  enabled: boolean;
  local: boolean;
}

export interface Auth {
  mode: AuthMode;
  signedIn: boolean;
  setup: boolean;
}

export interface Person {
  id: string;
  name: string;
  username: string;
  role: string;
  can: string[];
  maxDiscount: number;
}

export interface Carer {
  id: string;
  name: string;
  role: string;
}

export interface Balance {
  warehouse_id: string;
  name: string;
  qty: number;
}

export interface LedgerEntry {
  id: number;
  item_id: string;
  warehouse_id: string;
  document_id: string | null;
  delta: number;
  balance_after: number;
  unit_cost: number;
  occurred_at: string;
  reversal: boolean;
  number: string | null;
  type: DocumentType | null;
  reason: string | null;
  warehouse_name: string;
}

export interface LineInput {
  item_id: string;
  qty?: NumberInput;
  unit_cost?: NumberInput;
  actual_qty?: NumberInput;
}

export interface DocumentLine {
  id: number;
  document_id: string;
  item_id: string;
  qty: number;
  unit_cost: number;
  book_qty: number | null;
  actual_qty: number | null;
  code: string;
  name: string;
  unit: string;
  current_cost: number;
  stock: number;
  image?: string;
}

export interface Flow {
  day: string;
  in_value: number;
  out_value: number;
}

export interface TopItem {
  code: string;
  name: string;
  unit: string;
  qty: number;
}

export interface Aging {
  opening: number;
  current: number;
  d30: number;
  d60: number;
  over: number;
}

export interface DocRow {
  id: string;
  kind: string;
  number: string;
  status: string;
  customer_id: string;
  warehouse_id: string | null;
  quote_id: string | null;
  salesperson: string;
  channel: string;
  address: string;
  note: string;
  occurred_at: string;
  valid_until: string;
  expected_at: string;
  term_days: number;
  subtotal: number;
  discount: number;
  tax_rate: number;
  tax: number;
  fee: number;
  total: number;
  reason: string;
  created_at: string;
  closed_at: string | null;
  picking: string;
  book_id: string;
  rev: number;
  customer_name: string;
  customer_code: string;
  customer_phone: string;
  warehouse_name: string | null;
  stage: Stage;
  payment?: Payment;
  late_days: number;
  returned?: string;
  billed: number;
  paid: number;
  outstanding: number;
  due: string;
  remaining: number;
  revenue: number;
  cost: number;
  returned_total: number;
  net: number;
  goods: Picture[];
  line_count: number;
}

export interface SalesReceiptRow {
  id: string;
  number: string;
  kind: string;
  customer_id: string;
  order_id: string | null;
  return_id: string | null;
  shift_id: string | null;
  amount: number;
  method: string;
  note: string;
  occurred_at: string;
  cancelled: boolean;
  created_at: string;
  customer_name: string;
  customer_code: string;
  customer_address: string;
  customer_phone: string;
  order_number: string | null;
  return_number: string | null;
}

export interface Movement {
  at: string;
  number: string;
  kind: string;
  id?: string;
  order_id?: string;
  order_number: string | null;
  note?: string;
  amount: number;
  balance: number;
}

export interface SalesLineInput {
  item_id: string;
  qty: NumberInput;
  unit_price: NumberInput;
  discount_pct?: NumberInput;
  note?: string;
}

export interface Pay {
  amount: NumberInput;
  method?: string;
  note?: string;
}

export interface Picture {
  name: string;
  image: string;
}

export interface DocLine {
  id: number;
  doc_id: string;
  item_id: string;
  qty: number;
  unit_price: number;
  discount_pct: number;
  amount: number;
  note: string;
  code: string;
  name: string;
  unit: string;
  cost: number;
  stock: number;
  image: string;
  returned: number;
  returnable: number;
  return_value: number;
  delivered: number;
  left: number;
  available: number;
}

export interface DeliveryView {
  id: string;
  number: string;
  occurred_at: string;
  warehouse_id: string;
  qty: number;
  amount: number;
  revenue: number;
  cost: number;
  warehouse_name: string;
}

export interface Receipt {
  id: string;
  number: string;
  kind: string;
  customer_id: string;
  order_id: string | null;
  return_id: string | null;
  shift_id: string | null;
  amount: number;
  method: string;
  note: string;
  occurred_at: string;
  cancelled: boolean;
  created_at: string;
}

export interface ReturnRef {
  id: string;
  number: string;
  occurred_at: string;
  total: number;
  reason: string;
}

export interface DocRef {
  id: string;
  number: string;
  status?: string;
}

export interface QtyInput {
  item_id: string;
  qty: NumberInput;
}

export interface RefundInput {
  method?: string;
}

export interface ReturnRow {
  id: string;
  number: string;
  order_id: string;
  warehouse_id: string;
  reason: string;
  note: string;
  goods: number;
  tax: number;
  deduction: number;
  deduction_note: string;
  total: number;
  debt_offset: number;
  salesperson: string;
  occurred_at: string;
  cancelled: boolean;
  created_at: string;
  order_number: string;
  customer_id: string;
  customer_name: string;
  customer_code: string;
  customer_phone: string;
  warehouse_name: string;
  refunded: number;
  qty: number;
  pending: number;
  items: Picture[];
  line_count: number;
}

export interface ReturnLineView {
  id: number;
  return_id: string;
  item_id: string;
  qty: number;
  amount: number;
  unit_cost: number;
  code: string;
  name: string;
  unit: string;
  image: string;
}

export interface SalesLedgerEntry {
  id: number;
  item_id: string;
  warehouse_id: string;
  document_id: string | null;
  delta: number;
  balance_after: number;
  unit_cost: number;
  occurred_at: string;
  reversal: boolean;
  reason: string | null;
  warehouse_name: string;
  number: string | null;
  type: string | null;
  return_id?: string;
}

export interface DayFlow {
  day: string;
  revenue: number;
  collected: number;
}

export interface LateCustomer {
  id: string;
  name: string;
  overdue: number;
  late_days: number;
}

export interface TopCustomer {
  id: string;
  name: string;
  revenue: number;
}

export interface SalesTopItem {
  id: string;
  code: string;
  name: string;
  unit: string;
  qty: number;
  image: string;
}

export interface Step {
  at: string;
  status: DeliveryStatus;
  note?: string;
}

export interface MethodSum {
  method: string;
  amount: number;
}

export interface Move {
  id: number;
  shift_id: string;
  kind: string;
  amount: number;
  reason: string;
  method: string;
  at: string;
}

export interface RowError {
  row: number;
  message: string;
}

export interface Role {
  id: string;
  label: string;
  can: string[];
  maxDiscount: number;
}

export interface AccessUser {
  id: string;
  username: string;
  name: string;
  role: string;
  active: boolean;
  created_at: string;
  last_login: string | null;
}

export interface RoleInput {
  id: string;
  label: string;
  can: string[];
  maxDiscount: NumberInput;
}

export interface AccessEntry {
  id: number;
  at: string;
  user_id: string;
  user_name: string;
  action: string;
  event: string;
  target: string;
  detail: string;
  approved_by: string;
}

export interface VehicleTag {
  id: string;
  plate: string;
  plate_color: string;
  type: string;
  make: string;
  model: string;
  year: number | null;
  name: string;
}

export interface WarrantyLine {
  id: string;
  kind: WorkKind;
  item_id: string | null;
  service_id: string | null;
  code: string | null;
  name: string;
  number: string;
  job_id: string;
  delivered_at: string;
  until: string;
  until_km: number;
  live: boolean;
}

export interface AdvisedLine {
  id: string;
  kind: WorkKind;
  item_id: string | null;
  service_id: string | null;
  code: string | null;
  name: string;
  unit: string;
  qty: number;
  unit_price: number;
  hours: number;
  number: string;
  job_id: string;
  delivered_at: string;
  note: string;
}

export interface PastJobView {
  id: string;
  number: string;
  status: JobStatus;
  vehicle_id: string;
  customer_id: string;
  warehouse_id: string;
  km: number;
  fuel: number;
  complaint: string;
  condition: string;
  diagnosis: string;
  adviser: string;
  technician: string;
  bay: string;
  note: string;
  received_at: string;
  promised_at: string;
  planned_at: string;
  started_at: string | null;
  ready_at: string | null;
  delivered_at: string | null;
  cancelled_at: string | null;
  reason: string;
  parts: number;
  labour: number;
  discount: number;
  tax_rate: number;
  tax: number;
  total: number;
  rev: number;
  created_at: string;
  proposed: number;
  proposed_total: number;
  approved: number;
  done: number;
  line_count: number;
  to_issue: number;
  short: number;
  short_names: string[];
  stage: JobStage;
  paid: number;
  remaining: number;
  debt: number;
  late: boolean;
  plate: string;
  plate_color: string;
  vehicle_type: string;
  make: string;
  model: string;
  year: number | null;
  vehicle_color: string;
  vehicle_name: string;
  customer_name: string;
  customer_phone: string;
  work: WorkDone[];
}

export interface KitLineInput {
  item_id?: string;
  service_id?: string;
  qty: NumberInput;
}

export interface KitLine {
  kind: WorkKind;
  item_id: string | null;
  service_id: string | null;
  code: string;
  name: string;
  unit: string;
  qty: number;
  unit_price: number;
  hours: number;
  warranty_months: number;
  warranty_km: number;
}

export interface FitmentInput {
  make: string;
  model?: string;
  year_from?: NumberInput;
  year_to?: NumberInput;
}

export interface PartBalance {
  warehouse_id: string;
  name: string;
  qty: number;
  shelf: string;
  reserved: number;
}

export interface PartMove {
  id: number;
  item_id: string;
  warehouse_id: string;
  document_id: string | null;
  delta: number;
  balance_after: number;
  unit_cost: number;
  occurred_at: string;
  reversal: boolean;
  number: string | null;
  reason: string | null;
  warehouse_name: string;
  type: string | null;
  job_id: string | null;
  job_number: string | null;
  plate: string | null;
}

export interface Fitment {
  make: string;
  model: string;
  year_from: number | null;
  year_to: number | null;
}

export interface PartWait {
  job_id: string;
  number: string;
  need: number;
  short: number;
  plate: string;
  plate_color: string;
}

export interface NeedJob {
  id: string;
  number: string;
  short: number;
  plate: string;
  plate_color: string;
}

export interface PurchaseLine {
  item_id: string;
  supplier_id: string;
  qty: NumberInput;
  unit_cost?: NumberInput;
}

export interface GarageDocumentLine {
  id: number;
  document_id: string;
  item_id: string;
  qty: number;
  unit_cost: number;
  book_qty: number | null;
  actual_qty: number | null;
  code: string;
  name: string;
  unit: string;
  current_cost: number;
  stock: number;
  image?: string;
  shelf: string;
}

export interface JobLink {
  id: string;
  number: string;
  plate: string;
  status: JobStatus;
}

export interface WorkInput {
  id?: string;
  kind: WorkKind;
  item_id?: string;
  service_id?: string;
  name?: string;
  unit?: string;
  qty: NumberInput;
  unit_price: NumberInput;
  discount_pct?: NumberInput;
  warranty?: boolean;
  state?: WorkState;
  technician?: string;
  hours?: NumberInput;
  outside_cost?: NumberInput;
  note?: string;
}

export interface JobCounts {
  all: number;
  open: number;
  delivered: number;
  debt: number;
  cancelled: number;
}

export interface JobVehicle {
  id: string;
  plate: string;
  plate_key: string;
  plate_color: string;
  type: string;
  make: string;
  model: string;
  year: number | null;
  color: string;
  vin: string;
  engine_no: string;
  customer_id: string;
  note: string;
  next_date: string;
  next_km: number;
  remind_after: string;
  remind_note: string;
  reminded_at: string | null;
  created_at: string;
  km: number;
  km_at: string | null;
  km_now: number;
  km_day: number;
  learned: boolean;
  due: string;
  due_by: string;
  due_in: number | null;
  warranty: WarrantyLine[];
  advised: AdvisedLine[];
  name: string;
  last_km: number;
}

export interface LineView {
  id: string;
  job_id: string;
  seq: number;
  kind: WorkKind;
  item_id: string | null;
  service_id: string | null;
  name: string;
  unit: string;
  qty: number;
  unit_price: number;
  discount_pct: number;
  warranty: boolean;
  amount: number;
  state: WorkState;
  technician: string;
  hours: number;
  outside_cost: number;
  done: boolean;
  note: string;
  warranty_months: number;
  warranty_km: number;
  code: string;
  category: string | null;
  cost: number | null;
  stock: number;
  issued: number;
  left: number;
  short: number;
  available: number;
  shelf: string;
  fit: Fit;
}

export interface SlipView {
  id: string;
  number: string;
  status: Status;
  occurred_at: string;
  note: string;
  lines: SlipLine[];
}

export interface GarageReceipt {
  id: string;
  number: string;
  kind: MoneyKind;
  customer_id: string;
  job_id: string | null;
  amount: number;
  method: string;
  note: string;
  occurred_at: string;
  cancelled: boolean;
  created_at: string;
}

export interface HandLine {
  item_id: string;
  qty: NumberInput;
}

export interface PlanNow {
  day: string;
  hour: number;
}

export interface PlanDay {
  day: string;
  closed: boolean;
  jobs: number;
  booked: number;
  load: DayLoad;
  hours: number[];
  blocks: PlanBlock[];
}

export interface PlanAhead {
  day: string;
  closed: boolean;
  jobs: number;
  booked: number;
  load: DayLoad;
  calm: number;
}

export interface BookingType {
  id: string;
  label: string;
  kinds: string[];
  makes: BookingMake[];
}

export interface BookingHour {
  hour: number;
  free: boolean;
}

export interface BookingRow {
  id: string;
  code: string;
  status: BookingStatus;
  source: string;
  name: string;
  phone: string;
  plate: string;
  plate_key: string;
  type: string;
  make: string;
  model: string;
  work: string;
  complaint: string;
  starts_at: string;
  hours: number;
  note: string;
  reason: string;
  job_id: string | null;
  created_at: string;
  day: string;
  kinds: string[];
  overdue: boolean;
  vehicle_id: string;
  vehicle_name: string;
  plate_color: string;
  owner: string;
}

export interface GarageFlow {
  day: string;
  parts: number;
  labour: number;
  jobs: number;
}

export interface Owing {
  id: string;
  name: string;
  phone: string;
  receivable: number;
}

export interface TechnicianLine {
  name: string;
  jobs: number;
  hours: number;
  net: number;
  commission: number;
}

export interface SoldPart {
  id: string;
  code: string;
  name: string;
  unit: string;
  qty: number;
  net: number;
}

export interface SoldService {
  name: string;
  qty: number;
  net: number;
}

export interface SoldMake {
  name: string;
  jobs: number;
  net: number;
}

export interface FoundVehicle {
  id: string;
  plate: string;
  plate_color: string;
  name: string;
  customer_name: string;
  customer_phone: string;
  inside: boolean;
}

export interface FoundPart {
  id: string;
  code: string;
  name: string;
  unit: string;
  available: number;
  shelf: string;
  price: number;
  category: string | null;
}

export interface FoundJob {
  id: string;
  number: string;
  plate: string;
  plate_color: string;
  vehicle_name: string;
  status: JobStatus;
}

export interface FoundCustomer {
  id: string;
  name: string;
  phone: string;
  code: string;
}

export interface CareStep {
  days: number;
  kind: string;
  title: string;
}

export interface WorkDone {
  kind: WorkKind;
  name: string;
  qty: number;
  unit: string;
  warranty: boolean;
}

export interface SlipLine {
  qty: number;
  code: string;
  name: string;
  unit: string;
}

export interface PlanBlock {
  id: string;
  number: string;
  plate: string;
  plate_color: string;
  vehicle_name: string;
  customer_name: string;
  technician: string;
  bay: string;
  stage: JobStage;
  late: boolean;
  kind: string;
  guess: boolean;
  more: boolean;
  work: string[];
  booking: string;
  phone: string;
  start: number;
  end: number;
}

export interface BookingMake {
  name: string;
  models: string[];
}
