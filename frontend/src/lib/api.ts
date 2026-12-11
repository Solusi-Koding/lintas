export class ApiError extends Error {
  status: number;
  fields: Record<string, string[]>;

  constructor(status: number, message: string, fields: Record<string, string[]> = {}) {
    super(message);
    this.status = status;
    this.fields = fields;
  }
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(path, {
    method,
    credentials: 'same-origin',
    headers: {
      Accept: 'application/json',
      ...(body !== undefined ? { 'Content-Type': 'application/json' } : {}),
    },
    body: body !== undefined ? JSON.stringify(body) : undefined,
  });

  if (res.status === 204) {
    return undefined as T;
  }

  const text = await res.text();
  let data: any = {};
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = { message: text };
    }
  }

  if (!res.ok) {
    const fields: Record<string, string[]> = {};
    if (Array.isArray(data?.errors)) {
      for (const item of data.errors) {
        if (item?.field) {
          fields[item.field] = item.messages || [item.message || 'Tidak valid'];
        }
      }
    } else if (data?.errors && typeof data.errors === 'object') {
      Object.assign(fields, data.errors);
    }

    const firstFieldMsg = Object.values(fields).flat()[0];
    const message = firstFieldMsg || data?.message || `Terjadi kesalahan (${res.status})`;
    throw new ApiError(res.status, message, fields);
  }

  return data as T;
}

export const api = {
  get: <T>(path: string) => request<T>('GET', path),
  post: <T>(path: string, body?: unknown) => request<T>('POST', path, body),
  put: <T>(path: string, body?: unknown) => request<T>('PUT', path, body),
  del: <T>(path: string) => request<T>('DELETE', path),
  upload: async <T>(path: string, file: File): Promise<T> => {
    const fd = new FormData();
    fd.append('file', file);
    const res = await fetch(path, { method: 'POST', credentials: 'same-origin', body: fd });
    const text = await res.text();
    let data: any = {};
    if (text) {
      try {
        data = JSON.parse(text);
      } catch {
        data = { message: text };
      }
    }
    if (!res.ok) {
      throw new ApiError(res.status, data?.message || 'Gagal mengunggah gambar.');
    }
    return data as T;
  },
};

export interface User {
  id: number;
  name: string;
  email: string;
  role: string;
  pool_id: number | null;
  pool_name?: string;
}

export interface CompanySetting {
  id: number;
  company_name: string;
  tagline: string;
  description: string;
  address: string;
  city: string;
  phone: string;
  whatsapp: string;
  email: string;
  website: string;
  npwp: string;
  bank_name: string;
  bank_account_number: string;
  bank_account_holder: string;
  logo_url?: string;
  logo_in_docs?: boolean;
  booking_prefix: string;
  invoice_prefix: string;
  cancellation_hours: number;
  seat_hold_minutes: number;
}

export interface Pool {
  id: number;
  code: string;
  name: string;
  city: string;
  province: string;
  address: string;
  phone: string;
  facilities: string;
  is_hub: boolean;
  is_active: boolean;
}

export interface FleetClass {
  id: number;
  code: string;
  name: string;
  description: string;
  seat_capacity: number;
  seat_layout: string;
  amenities: string;
  is_active: boolean;
}

export interface Vehicle {
  id: number;
  code: string;
  plate_number: string;
  model: string;
  fleet_class_id: number;
  home_pool_id: number | null;
  seat_capacity: number;
  year: number;
  status: string;
  notes: string;
  fleet_class_code?: string;
  fleet_class_name?: string;
  home_pool_name?: string;
}

export interface Driver {
  id: number;
  code: string;
  name: string;
  phone: string;
  license_number: string;
  license_expiry: string;
  pool_id: number | null;
  status: string;
  notes: string;
  pool_name?: string;
}

export interface RouteItem {
  id: number;
  origin_pool_id: number;
  destination_pool_id: number;
  fleet_class_id: number;
  base_price: number;
  duration_minutes: number;
  distance_km: number;
  boarding_gate: string;
  is_active: boolean;
  origin_pool_code?: string;
  origin_pool_name?: string;
  origin_city?: string;
  destination_pool_code?: string;
  destination_pool_name?: string;
  destination_city?: string;
  fleet_class_code?: string;
  fleet_class_name?: string;
  seat_capacity?: number;
}

export interface Schedule {
  id: number;
  schedule_code: string;
  route_id: number;
  vehicle_id: number | null;
  driver_id: number | null;
  departure_date: string;
  departure_time: string;
  arrival_time: string;
  price: number;
  total_seats: number;
  status: string;
  notes: string;
  origin_pool_id: number;
  origin_pool_code: string;
  origin_pool_name: string;
  origin_city: string;
  origin_address?: string;
  destination_pool_id: number;
  destination_pool_code: string;
  destination_pool_name: string;
  destination_city: string;
  destination_address?: string;
  fleet_class_id: number;
  fleet_class_code: string;
  fleet_class_name: string;
  seat_layout: string;
  amenities: string;
  duration_minutes: number;
  distance_km: number;
  boarding_gate: string;
  vehicle_code?: string;
  vehicle_plate?: string;
  vehicle_model?: string;
  driver_name?: string;
  driver_phone?: string;
  booked_seats: number;
  available_seats: number;
}

export interface Booking {
  id: number;
  booking_code: string;
  schedule_id: number;
  customer_id: number | null;
  invoice_id: number | null;
  passenger_name: string;
  passenger_phone: string;
  passenger_email: string;
  pickup_notes: string;
  passenger_count: number;
  seat_numbers: string;
  ticket_subtotal: number;
  service_fee: number;
  discount_amount: number;
  total_amount: number;
  payment_method: string;
  payment_status: string;
  paid_amount: number;
  paid_at: string | null;
  status: string;
  checked_in_at: string | null;
  checked_in_by: string;
  notes: string;
  created_at: string;
  schedule_code?: string;
  departure_date?: string;
  departure_time?: string;
  arrival_time?: string;
  boarding_gate?: string;
  origin_pool_code?: string;
  origin_pool_name?: string;
  origin_city?: string;
  origin_address?: string;
  destination_pool_code?: string;
  destination_pool_name?: string;
  destination_city?: string;
  destination_address?: string;
  fleet_class_code?: string;
  fleet_class_name?: string;
  vehicle_code?: string;
  vehicle_plate?: string;
  driver_name?: string;
  customer_name?: string;
  invoice_number?: string;
}

export interface BookingSeat {
  id: number;
  booking_id: number;
  schedule_id: number;
  seat_number: string;
  passenger_name: string;
  passenger_phone: string;
  status: string;
  booking_code?: string;
  payment_method?: string;
  payment_status?: string;
  booking_status?: string;
}

export interface Customer {
  id: number;
  code: string;
  name: string;
  type: string;
  contact_person: string;
  phone: string;
  email: string;
  address: string;
  city: string;
  id_number: string;
  credit_limit: number;
  payment_terms_days: number;
  is_active: boolean;
  outstanding_balance?: number;
  total_bookings?: number;
}

export interface Invoice {
  id: number;
  invoice_number: string;
  customer_id: number;
  issue_date: string;
  due_date: string;
  subtotal: number;
  tax_amount: number;
  discount_amount: number;
  total_amount: number;
  paid_amount: number;
  status: string;
  notes: string;
  customer_name?: string;
  customer_phone?: string;
  customer_city?: string;
  booking_count?: number;
}

export interface Expense {
  id: number;
  expense_number: string;
  pool_id: number | null;
  schedule_id: number | null;
  category: string;
  description: string;
  amount: number;
  expense_date: string;
  payment_method: string;
  reference_no: string;
  pool_name?: string;
  schedule_code?: string;
}

export interface PageMeta {
  page: number;
  per_page: number;
  total: number;
  last_page: number;
}
