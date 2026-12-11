<script lang="ts">
  import { onMount } from 'svelte';
  import { Plus, Printer, Wallet, X, Eye, Trash2 } from '@lucide/svelte';
  import { api, type Booking, type BookingSeat, type Customer, type PageMeta, type Schedule } from '../../lib/api';
  import { BOOKING_STATUS_MAP, formatDateID, formatIDR, PAYMENT_STATUS_MAP, todayISO } from '../../lib/format';
  import Pagination from '../../components/Pagination.svelte';
  import SeatMap from '../../components/SeatMap.svelte';
  import PdfPreviewModal from '../../components/PdfPreviewModal.svelte';
  import TicketQrSvg from '../../components/TicketQrSvg.svelte';
  import BarcodeSvg from '../../components/BarcodeSvg.svelte';

  let bookings = $state<Booking[]>([]);
  let meta = $state<PageMeta>({ page: 1, per_page: 15, total: 0, last_page: 1 });
  let customers = $state<Customer[]>([]);
  let schedules = $state<Schedule[]>([]);

  let loading = $state(true);
  let search = $state('');
  let statusFilter = $state('');
  let paymentFilter = $state('');
  let dateFilter = $state('');

  let showCreate = $state(false);
  let selectedScheduleId = $state('');
  let activeSchedule = $state<Schedule | null>(null);
  let occupiedSeats = $state<string[]>([]);
  let selectedSeats = $state<string[]>([]);
  let customerId = $state('');
  let passengerName = $state('');
  let passengerPhone = $state('');
  let passengerEmail = $state('');
  let discountAmount = $state(0);
  let paymentMethod = $state<'cash' | 'qris' | 'transfer' | 'invoice'>('cash');
  let payNow = $state(true);
  let referenceNo = $state('');
  let notes = $state('');
  let createError = $state('');
  let creating = $state(false);

  let payBooking = $state<Booking | null>(null);
  let payForm = $state({ amount: 0, method: 'cash', reference_no: '', notes: '' });
  let payError = $state('');
  let paying = $state(false);

  let pdfUrl = $state('');
  let actionError = $state('');

  // Detail modal
  let detailBooking = $state<Booking | null>(null);
  let detailSeats = $state<BookingSeat[]>([]);

  async function openDetail(b: Booking) {
    const res = await api.get<{ booking: Booking; seats: BookingSeat[] }>(`/api/admin/bookings/${b.id}`);
    detailBooking = res.booking;
    detailSeats = res.seats || [];
  }

  async function deleteBooking(b: Booking) {
    try {
      await api.del(`/api/admin/bookings/${b.id}`);
      detailBooking = null;
      await loadBookings(meta.page);
    } catch (err: any) {
      alert(err?.message || 'Tiket tidak dapat dihapus.');
    }
  }

  onMount(async () => {
    const [custRes, schedRes] = await Promise.all([
      api.get<{ customers: Customer[] }>('/api/admin/customers?per_page=100'),
      api.get<{ schedules: Schedule[] }>('/api/admin/schedules?per_page=50'),
    ]);
    customers = custRes.customers || [];
    schedules = (schedRes.schedules || []).filter((s) => s.status === 'scheduled' || s.status === 'boarding');
    await loadBookings(1);
  });

  async function loadBookings(page = 1) {
    loading = true;
    try {
      const qs = new URLSearchParams({ page: String(page), per_page: '15' });
      if (search.trim()) qs.set('search', search.trim());
      if (statusFilter) qs.set('status', statusFilter);
      if (paymentFilter) qs.set('payment_status', paymentFilter);
      if (dateFilter) qs.set('departure_date', dateFilter);

      const res = await api.get<{ bookings: Booking[]; meta: PageMeta }>(`/api/admin/bookings?${qs.toString()}`);
      bookings = res.bookings || [];
      meta = res.meta;
    } finally {
      loading = false;
    }
  }

  async function openCreateModal() {
    showCreate = true;
    createError = '';
    selectedSeats = [];
    customerId = '';
    passengerName = '';
    passengerPhone = '';
    passengerEmail = '';
    discountAmount = 0;
    paymentMethod = 'cash';
    payNow = true;
    referenceNo = '';
    notes = '';

    if (schedules.length > 0 && !selectedScheduleId) {
      selectedScheduleId = String(schedules[0].id);
    }
    if (selectedScheduleId) {
      await loadScheduleSeats(Number(selectedScheduleId));
    }
  }

  async function loadScheduleSeats(schedId: number) {
    if (!schedId) return;
    const res = await api.get<{ schedule: Schedule; occupied_seats: string[] }>(`/api/public/schedules/${schedId}/seats`);
    activeSchedule = res.schedule;
    occupiedSeats = res.occupied_seats || [];
    selectedSeats = [];
  }

  function onCustomerChange() {
    const c = customers.find((item) => String(item.id) === customerId);
    if (c) {
      passengerName = c.contact_person || c.name;
      passengerPhone = c.phone;
      passengerEmail = c.email || '';
      if (c.type === 'corporate') {
        paymentMethod = 'invoice';
        payNow = false;
      }
    }
  }

  function toggleSeat(code: string) {
    if (selectedSeats.includes(code)) {
      selectedSeats = selectedSeats.filter((s) => s !== code);
    } else {
      selectedSeats = [...selectedSeats, code];
    }
  }

  const counterTotal = $derived(
    Math.max(0, (activeSchedule?.price || 0) * selectedSeats.length - Number(discountAmount || 0))
  );

  async function submitCounterBooking(e: Event) {
    e.preventDefault();
    if (!activeSchedule || selectedSeats.length === 0) {
      createError = 'Pilih jadwal dan minimal 1 kursi.';
      return;
    }
    creating = true;
    createError = '';
    try {
      await api.post('/api/admin/bookings', {
        schedule_id: activeSchedule.id,
        customer_id: customerId ? Number(customerId) : null,
        passenger_name: passengerName,
        passenger_phone: passengerPhone,
        passenger_email: passengerEmail,
        seats: selectedSeats.map((s) => ({
          seat_number: s,
          passenger_name: passengerName,
          passenger_phone: passengerPhone,
        })),
        discount_amount: Number(discountAmount) || 0,
        payment_method: paymentMethod,
        pay_now: paymentMethod !== 'invoice' && payNow,
        reference_no: referenceNo,
        notes,
      });
      showCreate = false;
      await loadBookings(1);
    } catch (err: any) {
      createError = err?.message || 'Gagal membuat pemesanan.';
    } finally {
      creating = false;
    }
  }

  async function updateStatus(b: Booking, status: string) {
    actionError = '';
    try {
      await api.post(`/api/admin/bookings/${b.id}/status`, { status });
      await loadBookings(meta.page);
    } catch (err: any) {
      actionError = err?.message || 'Status booking tidak dapat diubah.';
      await loadBookings(meta.page);
    }
  }

  function openPayment(b: Booking) {
    payBooking = b;
    payForm = {
      amount: Math.max(0, b.total_amount - b.paid_amount),
      method: b.payment_method === 'qris' || b.payment_method === 'transfer' ? b.payment_method : 'cash',
      reference_no: '',
      notes: '',
    };
    payError = '';
  }

  async function submitPayment(e: Event) {
    e.preventDefault();
    if (!payBooking) return;
    paying = true;
    payError = '';
    try {
      await api.post(`/api/admin/bookings/${payBooking.id}/payments`, {
        amount: Number(payForm.amount),
        method: payForm.method,
        reference_no: payForm.reference_no,
        payment_date: todayISO(),
        notes: payForm.notes,
      });
      payBooking = null;
      await loadBookings(meta.page);
    } catch (err: any) {
      payError = err?.message || 'Gagal mencatat pembayaran.';
    } finally {
      paying = false;
    }
  }
</script>

<div class="space-y-6">
  <div class="flex flex-wrap items-center justify-between gap-4">
    <div>
      <div class="text-xs font-semibold uppercase tracking-wider text-[#D96B27]">Ticketing &amp; Boarding</div>
      <h1 class="text-2xl sm:text-3xl font-bold text-[#0F2A24] mt-0.5">Pemesanan Tiket &amp; Loket</h1>
    </div>
    <button
      type="button"
      onclick={openCreateModal}
      class="inline-flex items-center gap-1.5 px-4 py-2.5 rounded-xl bg-[#D96B27] hover:bg-[#B85214] text-white text-sm font-semibold shadow-xs cursor-pointer"
    >
      <Plus class="w-4 h-4" /> Pesan Tiket Loket
    </button>
  </div>

  {#if actionError}
    <div class="rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-xs font-semibold text-rose-700">
      {actionError}
    </div>
  {/if}

  <!-- Filter Bar -->
  <form
    onsubmit={(e) => {
      e.preventDefault();
      loadBookings(1);
    }}
    class="grid grid-cols-1 gap-3 sm:grid-cols-12 rounded-2xl border border-[#DFDBD2] bg-white p-4 shadow-2xs"
  >
    <input
      type="text"
      bind:value={search}
      placeholder="Cari kode booking, nama, no HP, atau kursi…"
      class="sm:col-span-4 rounded-xl border border-[#DFDBD2] bg-[#FAF8F4] px-3.5 py-2.5 text-sm focus:border-[#0F2A24] focus:bg-white focus:outline-none"
    />
    <input type="date" bind:value={dateFilter} class="sm:col-span-2 rounded-xl border border-[#DFDBD2] bg-[#FAF8F4] px-3 py-2.5 text-sm" />
    <select bind:value={statusFilter} class="sm:col-span-2 rounded-xl border border-[#DFDBD2] bg-[#FAF8F4] px-3 py-2.5 text-sm">
      <option value="">Semua Status Tiket</option>
      <option value="booked">Dipesan</option>
      <option value="confirmed">Terkonfirmasi</option>
      <option value="checked_in">Check-In</option>
      <option value="boarded">Di Armada</option>
      <option value="completed">Selesai</option>
      <option value="cancelled">Batal</option>
    </select>
    <select bind:value={paymentFilter} class="sm:col-span-2 rounded-xl border border-[#DFDBD2] bg-[#FAF8F4] px-3 py-2.5 text-sm">
      <option value="">Semua Pembayaran</option>
      <option value="pending_verification">Menunggu Verifikasi</option>
      <option value="unpaid">Belum Bayar</option>
      <option value="partial">Sebagian</option>
      <option value="paid">Lunas</option>
    </select>
    <button type="submit" class="sm:col-span-2 rounded-xl bg-[#0F2A24] hover:bg-[#163B32] text-white px-4 py-2.5 text-sm font-semibold cursor-pointer">
      Terapkan
    </button>
  </form>

  <!-- Bookings Table -->
  <div class="rounded-2xl border border-[#DFDBD2] bg-white overflow-hidden shadow-xs">
    {#if loading}
      <p class="p-8 text-sm text-[#445B55]">Memuat data pemesanan…</p>
    {:else if bookings.length === 0}
      <p class="p-8 text-sm text-[#445B55]">Belum ada pemesanan yang cocok.</p>
    {:else}
      <div class="overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="bg-[#FAF8F4] text-[11px] font-mono text-[#445B55] uppercase border-b border-[#DFDBD2]">
            <tr>
              <th class="text-left px-4 py-3">Kode Booking</th>
              <th class="text-left px-4 py-3">Penumpang</th>
              <th class="text-left px-4 py-3">Jadwal &amp; Rute</th>
              <th class="text-left px-4 py-3">Kursi</th>
              <th class="text-right px-4 py-3">Total &amp; Bayar</th>
              <th class="text-left px-4 py-3">Status</th>
              <th class="text-right px-4 py-3">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-[#EFECE5]">
            {#each bookings as b}
              {@const st = BOOKING_STATUS_MAP[b.status] || { label: b.status, cls: '' }}
              {@const ps = PAYMENT_STATUS_MAP[b.payment_status] || { label: b.payment_status, cls: '' }}
              <tr class="hover:bg-[#FAF8F4]/70">
                <td class="px-4 py-3.5">
                  <div class="font-mono text-xs font-bold text-[#0F2A24]">{b.booking_code}</div>
                  <div class="text-[11px] font-mono text-[#445B55]">{b.schedule_code}</div>
                </td>
                <td class="px-4 py-3.5">
                  <div class="font-bold text-[#0F2A24]">{b.passenger_name}</div>
                  <div class="text-xs text-[#445B55]">{b.passenger_phone}</div>
                </td>
                <td class="px-4 py-3.5 text-xs">
                  <div class="font-semibold text-[#0F2A24]">{b.origin_pool_code} &rarr; {b.destination_pool_code}</div>
                  <div class="text-[#445B55] tabular-nums">
                    {formatDateID(b.departure_date)} &bull; {b.departure_time} WIB ({b.fleet_class_code})
                  </div>
                </td>
                <td class="px-4 py-3.5 font-mono text-xs font-bold text-[#0F2A24]">{b.seat_numbers}</td>
                <td class="px-4 py-3.5 text-right">
                  <div class="font-mono font-bold text-[#0F2A24] tabular-nums">{formatIDR(b.total_amount)}</div>
                  <div class="flex items-center justify-end gap-1 mt-0.5">
                    <span class={`rounded-full border px-2 py-0.5 text-[10px] font-semibold ${ps.cls}`}>{ps.label}</span>
                    <span class="font-mono text-[10px] text-[#445B55] uppercase">{b.payment_method}</span>
                  </div>
                </td>
                <td class="px-4 py-3.5">
                  <select
                    value={b.status}
                    onchange={(e) => updateStatus(b, (e.currentTarget as HTMLSelectElement).value)}
                    class={`rounded-full border px-2.5 py-1 text-xs font-semibold ${st.cls}`}
                  >
                    <option value="booked">Dipesan</option>
                    <option value="confirmed">Terkonfirmasi</option>
                    <option value="checked_in">Check-In</option>
                    <option value="boarded">Di Armada</option>
                    <option value="completed">Selesai</option>
                    <option value="cancelled">Batal</option>
                    <option value="no_show">No Show</option>
                  </select>
                </td>
                <td class="px-4 py-3.5 text-right space-x-1.5 whitespace-nowrap">
                  {#if b.payment_status !== 'paid' && !b.invoice_id && b.status !== 'cancelled'}
                    <button
                      type="button"
                      onclick={() => openPayment(b)}
                      class="inline-flex items-center gap-1 rounded-xl px-2.5 py-1.5 text-xs font-bold text-white cursor-pointer {b.payment_status === 'pending_verification' ? 'bg-sky-600 hover:bg-sky-700' : 'bg-[#D96B27] hover:bg-[#B85214]'}"
                    >
                      <Wallet class="w-3.5 h-3.5" /> {b.payment_status === 'pending_verification' ? 'Verifikasi' : 'Bayar'}
                    </button>
                  {/if}
                  <button
                    type="button"
                    onclick={() => openDetail(b)}
                    class="inline-flex items-center gap-1 rounded-xl border border-[#DFDBD2] bg-white hover:border-[#0F2A24] px-2.5 py-1.5 text-xs font-semibold cursor-pointer"
                    title="Lihat detail penumpang"
                  >
                    <Eye class="w-3.5 h-3.5" /> Detail
                  </button>
                  <button
                    type="button"
                    onclick={() => (pdfUrl = `/api/admin/bookings/${b.id}/pdf`)}
                    class="inline-flex items-center gap-1 rounded-xl border border-[#DFDBD2] bg-white hover:border-[#0F2A24] px-2.5 py-1.5 text-xs font-semibold cursor-pointer"
                  >
                    <Printer class="w-3.5 h-3.5" /> E-Ticket
                  </button>
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
      <div class="px-4 pb-4">
        <Pagination {meta} onPageChange={(p) => loadBookings(p)} />
      </div>
    {/if}
  </div>
</div>

<!-- Counter Booking Modal -->
{#if showCreate}
  <div class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
    <div class="max-h-[92vh] w-full max-w-4xl overflow-y-auto rounded-2xl border border-[#DFDBD2] bg-[#FAF8F4] shadow-2xl overflow-hidden">
      <div class="bg-[#0F2A24] text-white px-6 py-4 flex items-center justify-between">
        <h2 class="text-xl font-bold">Pemesanan Tiket Loket</h2>
        <button
          type="button"
          onclick={() => (showCreate = false)}
          class="p-1.5 rounded-lg bg-white/10 hover:bg-white/20 text-white cursor-pointer"
        >
          <X class="w-4 h-4" />
        </button>
      </div>

      <form onsubmit={submitCounterBooking} class="p-6 grid grid-cols-1 gap-6 md:grid-cols-12 items-start">
        <div class="md:col-span-5 space-y-4">
          <div>
            <label for="cb-sched" class="mb-1 block text-xs font-semibold text-[#445B55]">Pilih Jadwal</label>
            <select
              id="cb-sched"
              bind:value={selectedScheduleId}
              onchange={() => loadScheduleSeats(Number(selectedScheduleId))}
              class="w-full rounded-xl border border-[#DFDBD2] bg-white px-3 py-2.5 text-xs font-semibold"
            >
              {#each schedules as s}
                <option value={String(s.id)}>
                  {s.departure_date} {s.departure_time} | {s.origin_pool_code}→{s.destination_pool_code} ({s.fleet_class_code}) — Sisa {s.available_seats}
                </option>
              {/each}
            </select>
          </div>

          {#if activeSchedule}
            <SeatMap
              seatLayoutJson={activeSchedule.seat_layout}
              occupiedSeats={occupiedSeats}
              selectedSeats={selectedSeats}
              onToggle={toggleSeat}
            />
          {/if}
        </div>

        <div class="md:col-span-7 space-y-3 rounded-2xl bg-white border border-[#DFDBD2] p-5">
          <div>
            <label for="cb-cust" class="mb-1 block text-xs font-semibold text-[#445B55]">Pelanggan / Korporat (opsional)</label>
            <select id="cb-cust" bind:value={customerId} onchange={onCustomerChange} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2.5 text-sm">
              <option value="">-- Penumpang Walk-in --</option>
              {#each customers as c}
                <option value={String(c.id)}>{c.name} ({c.type === 'corporate' ? 'Korporat' : 'Individu'})</option>
              {/each}
            </select>
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div>
              <label for="cb-name" class="mb-1 block text-xs font-semibold text-[#445B55]">Nama Penumpang *</label>
              <input id="cb-name" type="text" required bind:value={passengerName} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2.5 text-sm" />
            </div>
            <div>
              <label for="cb-phone" class="mb-1 block text-xs font-semibold text-[#445B55]">No. HP / WhatsApp *</label>
              <input id="cb-phone" type="tel" required bind:value={passengerPhone} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2.5 text-sm" />
            </div>
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div>
              <label for="cb-disc" class="mb-1 block text-xs font-semibold text-[#445B55]">Diskon (IDR)</label>
              <input id="cb-disc" type="number" min="0" bind:value={discountAmount} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2.5 text-sm" />
            </div>
            <div>
              <label for="cb-pm" class="mb-1 block text-xs font-semibold text-[#445B55]">Metode Pembayaran</label>
              <select id="cb-pm" bind:value={paymentMethod} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2.5 text-sm">
                <option value="cash">Tunai Loket (Cash)</option>
                <option value="qris">QRIS</option>
                <option value="transfer">Transfer Bank</option>
                <option value="invoice">Invoice Korporat (Tempo)</option>
              </select>
            </div>
          </div>

          {#if paymentMethod !== 'invoice'}
            <div class="grid grid-cols-2 gap-3 items-center pt-1">
              <label class="flex items-center gap-2 text-xs font-semibold cursor-pointer">
                <input type="checkbox" bind:checked={payNow} />
                <span>Langsung catat lunas</span>
              </label>
              <input type="text" bind:value={referenceNo} placeholder="No. Referensi / EDC" class="rounded-xl border border-[#DFDBD2] px-3 py-2 text-xs" />
            </div>
          {/if}

          <div>
            <label for="cb-notes" class="mb-1 block text-xs font-semibold text-[#445B55]">Catatan</label>
            <input id="cb-notes" type="text" bind:value={notes} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2.5 text-sm" />
          </div>

          {#if createError}
            <p class="text-xs text-rose-600 font-medium">{createError}</p>
          {/if}

          <div class="border-t border-[#EFECE5] pt-4 flex items-center justify-between">
            <div>
              <p class="text-xs font-mono text-[#445B55]">
                Kursi: {selectedSeats.length > 0 ? selectedSeats.join(', ') : '-'}
              </p>
              <p class="text-2xl font-extrabold text-[#0F2A24] tabular-nums">{formatIDR(counterTotal)}</p>
            </div>
            <button
              type="submit"
              disabled={creating || selectedSeats.length === 0}
              class="rounded-xl bg-[#D96B27] hover:bg-[#B85214] text-white px-5 py-2.5 text-xs font-bold cursor-pointer disabled:opacity-50"
            >
              {creating ? 'Menyimpan…' : 'Terbitkan Tiket'}
            </button>
          </div>
        </div>
      </form>
    </div>
  </div>
{/if}

<!-- Record Payment Modal -->
{#if payBooking}
  <div class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
    <div class="w-full max-w-md rounded-2xl border border-[#DFDBD2] bg-white p-6 shadow-2xl space-y-4">
      <h2 class="text-xl font-bold text-[#0F2A24]">Catat Pembayaran Tiket</h2>
      <p class="text-xs font-mono text-[#445B55]">
        {payBooking.booking_code} &bull; Sisa tagihan {formatIDR(payBooking.total_amount - payBooking.paid_amount)}
      </p>
      <form onsubmit={submitPayment} class="space-y-3">
        {#if payBooking.notes}
          <div class="rounded-xl bg-sky-50 border border-sky-200 px-3.5 py-2.5 text-xs text-sky-900 whitespace-pre-line">
            <strong class="block mb-0.5">Info / Bukti dari Penumpang:</strong>
            {payBooking.notes}
          </div>
        {/if}
        <div>
          <label for="p-amt" class="mb-1 block text-xs font-semibold text-[#445B55]">Nominal</label>
          <input id="p-amt" type="number" min="1" bind:value={payForm.amount} required class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2.5 text-sm" />
        </div>
        <div>
          <label for="p-mth" class="mb-1 block text-xs font-semibold text-[#445B55]">Metode</label>
          <select id="p-mth" bind:value={payForm.method} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2.5 text-sm">
            <option value="cash">Tunai (Cash)</option>
            <option value="qris">QRIS</option>
            <option value="transfer">Transfer Bank</option>
          </select>
        </div>
        <div>
          <label for="p-ref" class="mb-1 block text-xs font-semibold text-[#445B55]">Nomor Referensi</label>
          <input id="p-ref" type="text" bind:value={payForm.reference_no} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2.5 text-sm" />
        </div>
        {#if payError}
          <p class="text-xs text-rose-600">{payError}</p>
        {/if}
        <div class="flex justify-end gap-2 pt-3 border-t border-[#EFECE5]">
          <button type="button" onclick={() => (payBooking = null)} class="rounded-xl border border-[#DFDBD2] px-4 py-2 text-xs font-semibold cursor-pointer">
            Batal
          </button>
          <button type="submit" disabled={paying} class="rounded-xl bg-[#D96B27] text-white px-5 py-2 text-xs font-bold cursor-pointer">
            {paying ? 'Menyimpan…' : 'Simpan Pembayaran'}
          </button>
        </div>
      </form>
    </div>
  </div>
{/if}

<!-- Booking Detail Modal -->
{#if detailBooking}
  <div class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
    <div class="w-full max-w-lg rounded-2xl border border-[#DFDBD2] bg-white shadow-2xl overflow-hidden">
      <div class="bg-[#0F2A24] text-white px-6 py-4 flex items-center justify-between">
        <div>
          <div class="font-mono text-xs text-[#E5A93C]">{detailBooking.booking_code}</div>
          <h2 class="text-lg font-bold">{detailBooking.passenger_name}</h2>
        </div>
        <button type="button" onclick={() => (detailBooking = null)} class="p-1.5 rounded-lg bg-white/10 text-white cursor-pointer">
          <X class="w-4 h-4" />
        </button>
      </div>
      <div class="p-6 space-y-4">
        <div class="grid grid-cols-2 gap-3 text-xs">
          <div>
            <div class="text-[#445B55]">Rute &amp; Jadwal</div>
            <div class="font-bold text-[#0F2A24] mt-0.5">
              {detailBooking.origin_pool_code} &rarr; {detailBooking.destination_pool_code} ({detailBooking.departure_time})
            </div>
          </div>
          <div>
            <div class="text-[#445B55]">Total &amp; Status</div>
            <div class="font-mono font-bold text-[#0F2A24] mt-0.5">
              {formatIDR(detailBooking.total_amount)} ({detailBooking.payment_status})
            </div>
          </div>
        </div>
        {#if detailBooking.pickup_notes}
          <div class="rounded-xl bg-[#FAF8F4] border border-[#DFDBD2] px-3 py-2 text-xs text-[#445B55]">
            Catatan: {detailBooking.pickup_notes}
          </div>
        {/if}
        <div class="space-y-1.5">
          <div class="text-xs font-mono uppercase text-[#445B55] font-semibold">Penumpang Per Kursi</div>
          {#each detailSeats as s}
            <div class="flex items-center justify-between rounded-xl border border-[#EFECE5] px-3 py-2 text-xs">
              <span><strong class="font-mono text-[#0F2A24] mr-2">{s.seat_number}</strong> {s.passenger_name}</span>
              <span class="font-mono text-[#D96B27] uppercase">{s.status}</span>
            </div>
          {/each}
        </div>
        <div class="flex flex-wrap items-center justify-center gap-4 rounded-xl border border-[#EFECE5] bg-[#FAF8F4] p-3">
          <TicketQrSvg
            value={`${typeof window !== 'undefined' ? window.location.origin : ''}/cek-tiket/${encodeURIComponent(detailBooking.booking_code)}`}
            code={detailBooking.booking_code}
            sizeClass="h-20 w-20"
          />
          <BarcodeSvg code={detailBooking.booking_code} height={36} />
        </div>
        <div class="flex justify-between items-center pt-3 border-t border-[#EFECE5]">
          {#if !detailBooking.invoice_id}
            <button
              type="button"
              onclick={() => deleteBooking(detailBooking!)}
              class="inline-flex items-center gap-1 rounded-xl border border-rose-200 px-3 py-2 text-xs font-semibold text-rose-700 cursor-pointer"
            >
              <Trash2 class="w-3.5 h-3.5" /> Hapus Booking
            </button>
          {:else}
            <span></span>
          {/if}
          <button
            type="button"
            onclick={() => (pdfUrl = `/api/admin/bookings/${detailBooking!.id}/pdf`)}
            class="rounded-xl bg-[#0F2A24] text-white px-4 py-2 text-xs font-bold cursor-pointer"
          >
            Buka E-Ticket PDF
          </button>
        </div>
      </div>
    </div>
  </div>
{/if}

<PdfPreviewModal url={pdfUrl} title="E-Ticket & Boarding Pass" onClose={() => (pdfUrl = '')} />
