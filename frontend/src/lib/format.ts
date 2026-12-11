export function formatIDR(value: number | null | undefined): string {
  const num = Number(value ?? 0);
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0,
  }).format(num);
}

export function formatDateID(iso: string | null | undefined): string {
  if (!iso) return '-';
  const d = new Date(iso.length === 10 ? iso + 'T00:00:00' : iso);
  if (Number.isNaN(d.getTime())) return iso;
  return new Intl.DateTimeFormat('id-ID', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
  }).format(d);
}

export function formatDateTimeID(iso: string | null | undefined): string {
  if (!iso) return '-';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return new Intl.DateTimeFormat('id-ID', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  }).format(d);
}

export function formatDuration(minutes: number | null | undefined): string {
  const m = Number(minutes ?? 0);
  if (m <= 0) return '-';
  const h = Math.floor(m / 60);
  const rem = m % 60;
  if (h === 0) return `${rem} mnt`;
  if (rem === 0) return `${h} jam`;
  return `${h} jam ${rem} mnt`;
}

export function todayISO(): string {
  const now = new Date();
  const y = now.getFullYear();
  const m = String(now.getMonth() + 1).padStart(2, '0');
  const d = String(now.getDate()).padStart(2, '0');
  return `${y}-${m}-${d}`;
}

export const SCHEDULE_STATUS_MAP: Record<string, { label: string; cls: string }> = {
  scheduled: { label: 'Terjadwal', cls: 'bg-stone-100 text-stone-800 border-stone-300' },
  boarding: { label: 'Boarding', cls: 'bg-emerald-50 text-emerald-800 border-emerald-300' },
  departed: { label: 'Berangkat', cls: 'bg-amber-50 text-amber-800 border-amber-300' },
  arrived: { label: 'Tiba', cls: 'bg-slate-100 text-slate-700 border-slate-300' },
  cancelled: { label: 'Dibatalkan', cls: 'bg-red-50 text-red-700 border-red-300' },
};

export const BOOKING_STATUS_MAP: Record<string, { label: string; cls: string }> = {
  booked: { label: 'Dipesan', cls: 'bg-stone-100 text-stone-800 border-stone-300' },
  confirmed: { label: 'Terkonfirmasi', cls: 'bg-emerald-50 text-emerald-800 border-emerald-300' },
  checked_in: { label: 'Check-In', cls: 'bg-teal-50 text-teal-800 border-teal-300' },
  boarded: { label: 'Di Armada', cls: 'bg-amber-50 text-amber-800 border-amber-300' },
  completed: { label: 'Selesai', cls: 'bg-slate-100 text-slate-700 border-slate-300' },
  cancelled: { label: 'Batal', cls: 'bg-red-50 text-red-700 border-red-300' },
  no_show: { label: 'No Show', cls: 'bg-rose-50 text-rose-700 border-rose-300' },
};

export const PAYMENT_STATUS_MAP: Record<string, { label: string; cls: string }> = {
  unpaid: { label: 'Belum Bayar', cls: 'bg-amber-50 text-amber-800 border-amber-300' },
  pending_verification: { label: 'Menunggu Verifikasi', cls: 'bg-sky-50 text-sky-800 border-sky-300' },
  partial: { label: 'Sebagian', cls: 'bg-orange-50 text-orange-800 border-orange-300' },
  paid: { label: 'Lunas', cls: 'bg-emerald-50 text-emerald-800 border-emerald-300' },
  refunded: { label: 'Refund', cls: 'bg-slate-100 text-slate-700 border-slate-300' },
  void: { label: 'Void', cls: 'bg-red-50 text-red-700 border-red-300' },
  overdue: { label: 'Jatuh Tempo', cls: 'bg-red-50 text-red-700 border-red-300' },
};
