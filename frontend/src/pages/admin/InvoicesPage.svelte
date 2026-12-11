<script lang="ts">
  import { onMount } from 'svelte';
  import { api, type Booking, type Customer, type Invoice, type PageMeta } from '../../lib/api';
  import { formatDateID, formatIDR, PAYMENT_STATUS_MAP, todayISO } from '../../lib/format';
  import Pagination from '../../components/Pagination.svelte';
  import PdfPreviewModal from '../../components/PdfPreviewModal.svelte';

  let invoices = $state<Invoice[]>([]);
  let meta = $state<PageMeta>({ page: 1, per_page: 15, total: 0, last_page: 1 });
  let customers = $state<Customer[]>([]);
  let unbilledBookings = $state<Booking[]>([]);
  let loading = $state(true);
  let actionErr = $state('');

  let showCreate = $state(false);
  let selectedCustomerId = $state('');
  let selectedBookingIds = $state<number[]>([]);
  let issueDate = $state(todayISO());
  let dueDate = $state('');
  let notes = $state('');
  let createErr = $state('');

  let payInv = $state<Invoice | null>(null);
  let payAmount = $state(0);
  let payMethod = $state('transfer');
  let payRef = $state('');
  let payErr = $state('');

  let pdfUrl = $state('');

  onMount(async () => {
    const cRes = await api.get<{ customers: Customer[] }>('/api/admin/customers?type=corporate&per_page=100');
    customers = cRes.customers || [];
    await loadInvoices(1);
  });

  async function loadInvoices(page = 1) {
    loading = true;
    try {
      const res = await api.get<{ invoices: Invoice[]; meta: PageMeta }>(`/api/admin/invoices?page=${page}&per_page=15`);
      invoices = res.invoices || [];
      meta = res.meta;
    } finally {
      loading = false;
    }
  }

  async function openCreate() {
    createErr = '';
    selectedBookingIds = [];
    if (customers.length > 0 && !selectedCustomerId) {
      selectedCustomerId = String(customers[0].id);
    }
    const bRes = await api.get<{ bookings: Booking[] }>('/api/admin/bookings?per_page=100');
    unbilledBookings = (bRes.bookings || []).filter(
      (b) => b.payment_method === 'invoice' && !b.invoice_id && b.status !== 'cancelled'
    );
    showCreate = true;
  }

  const filteredCustomerBookings = $derived(
    unbilledBookings.filter((b) => String(b.customer_id) === selectedCustomerId)
  );

  function toggleBooking(id: number) {
    if (selectedBookingIds.includes(id)) {
      selectedBookingIds = selectedBookingIds.filter((x) => x !== id);
    } else {
      selectedBookingIds = [...selectedBookingIds, id];
    }
  }

  async function submitInvoice(e: Event) {
    e.preventDefault();
    createErr = '';
    try {
      await api.post('/api/admin/invoices', {
        customer_id: Number(selectedCustomerId),
        booking_ids: selectedBookingIds,
        issue_date: issueDate,
        due_date: dueDate,
        notes,
      });
      showCreate = false;
      await loadInvoices(1);
    } catch (err: any) {
      createErr = err?.message || 'Gagal membuat invoice.';
    }
  }

  function openPay(inv: Invoice) {
    payInv = inv;
    payAmount = Math.max(0, inv.total_amount - inv.paid_amount);
    payMethod = 'transfer';
    payRef = '';
    payErr = '';
  }

  async function submitPay(e: Event) {
    e.preventDefault();
    if (!payInv) return;
    payErr = '';
    try {
      await api.post(`/api/admin/invoices/${payInv.id}/payments`, {
        amount: Number(payAmount),
        method: payMethod,
        reference_no: payRef,
        payment_date: todayISO(),
      });
      payInv = null;
      await loadInvoices(meta.page);
    } catch (err: any) {
      payErr = err?.message || 'Gagal mencatat pelunasan.';
    }
  }

  async function voidInv(inv: Invoice) {
    actionErr = '';
    if (!confirm(`Batalkan (void) invoice ${inv.invoice_number}?`)) return;
    try {
      await api.post(`/api/admin/invoices/${inv.id}/void`);
      await loadInvoices(meta.page);
    } catch (err: any) {
      actionErr = err?.message || 'Gagal void invoice.';
    }
  }
</script>

<div class="space-y-6">
  <div class="flex flex-col gap-4 border-b border-black/8 pb-5 sm:flex-row sm:items-end sm:justify-between">
    <div>
      <p class="text-[11px] font-bold uppercase tracking-widest text-[#D96B27]">Tagihan B2B</p>
      <h1 class="mt-1 font-display text-3xl font-bold text-[#0F2A24]">Invoice Korporat</h1>
      <p class="mt-1 text-sm text-black/55">
        Tagihan perjalanan dinas perusahaan mitra dan pelacakan jatuh tempo.
      </p>
    </div>
    <button
      type="button"
      onclick={openCreate}
      class="rounded-xl bg-[#0F2A24] px-4 py-2.5 text-xs font-semibold text-white transition-colors hover:bg-[#19453B] cursor-pointer"
    >
      + Buat Invoice
    </button>
  </div>

  {#if actionErr}
    <div class="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-xs font-medium text-red-700">
      {actionErr}
    </div>
  {/if}

  <div class="overflow-hidden rounded-2xl border border-black/8 bg-white shadow-xs">
    {#if loading}
      <div class="p-8 text-center text-sm text-black/45">Memuat invoice…</div>
    {:else if invoices.length === 0}
      <div class="p-8 text-center text-sm text-black/45">Belum ada invoice korporat.</div>
    {:else}
      <div class="overflow-x-auto">
        <table class="w-full border-collapse text-left text-sm">
          <thead>
            <tr class="border-b border-black/8 bg-[#FAF8F4] text-[11px] font-bold uppercase tracking-wider text-black/50">
              <th class="px-4 py-3">No. Invoice</th>
              <th class="px-4 py-3">Perusahaan Mitra</th>
              <th class="px-4 py-3">Terbit &amp; Tempo</th>
              <th class="px-4 py-3 text-right">Total</th>
              <th class="px-4 py-3 text-right">Terbayar</th>
              <th class="px-4 py-3">Status</th>
              <th class="px-4 py-3 text-right">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-black/6">
            {#each invoices as inv}
              {@const st = PAYMENT_STATUS_MAP[inv.status] || { label: inv.status, cls: '' }}
              <tr class="transition-colors hover:bg-[#FAF8F4]/70">
                <td class="px-4 py-3.5 font-mono text-xs font-semibold text-[#0F2A24]">{inv.invoice_number}</td>
                <td class="px-4 py-3.5 font-semibold text-[#0F2A24]">{inv.customer_name}</td>
                <td class="px-4 py-3.5 text-xs text-black/65 tabular-nums">
                  {formatDateID(inv.issue_date)} — s.d. {formatDateID(inv.due_date)}
                </td>
                <td class="px-4 py-3.5 text-right font-semibold tabular-nums text-[#0F2A24]">
                  {formatIDR(inv.total_amount)}
                </td>
                <td class="px-4 py-3.5 text-right tabular-nums text-black/70">
                  {formatIDR(inv.paid_amount)}
                </td>
                <td class="px-4 py-3.5">
                  <span class={`inline-block rounded-lg border px-2.5 py-0.5 text-[11px] font-semibold ${st.cls}`}>
                    {st.label}
                  </span>
                </td>
                <td class="px-4 py-3.5 text-right space-x-1.5 whitespace-nowrap">
                  {#if inv.status !== 'paid' && inv.status !== 'void'}
                    <button
                      type="button"
                      onclick={() => openPay(inv)}
                      class="rounded-lg bg-[#D96B27] px-3 py-1.5 text-xs font-semibold text-white transition-colors hover:bg-[#bf581a] cursor-pointer"
                    >
                      Bayar
                    </button>
                  {/if}
                  {#if inv.paid_amount === 0 && inv.status !== 'void'}
                    <button
                      type="button"
                      onclick={() => voidInv(inv)}
                      class="rounded-lg border border-black/15 px-3 py-1.5 text-xs font-semibold text-[#0F2A24] transition-colors hover:bg-black/5 cursor-pointer"
                    >
                      Void
                    </button>
                  {/if}
                  <button
                    type="button"
                    onclick={() => (pdfUrl = `/api/admin/invoices/${inv.id}/pdf`)}
                    class="rounded-lg border border-black/15 px-3 py-1.5 text-xs font-semibold text-[#0F2A24] transition-colors hover:bg-black/5 cursor-pointer"
                  >
                    PDF
                  </button>
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
      <div class="px-4 pb-4">
        <Pagination {meta} onPageChange={(p) => loadInvoices(p)} />
      </div>
    {/if}
  </div>
</div>

{#if showCreate}
  <div class="fixed inset-0 z-[400] flex items-center justify-center bg-black/60 p-4 backdrop-blur-sm">
    <div class="w-full max-w-lg rounded-2xl border border-black/10 bg-white p-6 shadow-2xl space-y-4">
      <h2 class="font-display text-2xl font-bold text-[#0F2A24]">Buat Invoice Korporat</h2>
      <form onsubmit={submitInvoice} class="space-y-3.5">
        <div>
          <label for="i-cust" class="mb-1 block text-xs font-semibold text-black/60">Perusahaan Mitra</label>
          <select
            id="i-cust"
            bind:value={selectedCustomerId}
            onchange={() => (selectedBookingIds = [])}
            class="w-full rounded-xl border border-black/15 bg-white px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
          >
            {#each customers as c}
              <option value={String(c.id)}>{c.name}</option>
            {/each}
          </select>
        </div>
        <div class="max-h-48 overflow-y-auto rounded-xl border border-black/12 bg-[#FAF8F4] p-3.5 space-y-2">
          <p class="text-xs font-semibold text-black/55">Pilih tiket metode Invoice yang belum ditagih:</p>
          {#if filteredCustomerBookings.length === 0}
            <p class="text-xs text-black/45">Tidak ada tiket invoice yang belum tertagih untuk klien ini.</p>
          {:else}
            {#each filteredCustomerBookings as b}
              <label class="flex items-center justify-between rounded-lg bg-white px-3 py-2 text-xs shadow-2xs cursor-pointer">
                <span class="flex items-center gap-2.5">
                  <input type="checkbox" checked={selectedBookingIds.includes(b.id)} onchange={() => toggleBooking(b.id)} />
                  <span class="font-medium text-[#0F2A24]">{b.booking_code} — {b.passenger_name} ({b.seat_numbers})</span>
                </span>
                <span class="font-semibold tabular-nums text-[#0F2A24]">{formatIDR(b.total_amount)}</span>
              </label>
            {/each}
          {/if}
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label for="i-iss" class="mb-1 block text-xs font-semibold text-black/60">Tgl Terbit</label>
            <input
              id="i-iss"
              type="date"
              bind:value={issueDate}
              class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
            />
          </div>
          <div>
            <label for="i-due" class="mb-1 block text-xs font-semibold text-black/60">Jatuh Tempo</label>
            <input
              id="i-due"
              type="date"
              bind:value={dueDate}
              class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
            />
          </div>
        </div>
        {#if createErr}
          <p class="rounded-lg bg-red-50 px-3 py-2 text-xs font-medium text-red-700">{createErr}</p>
        {/if}
        <div class="flex justify-end gap-2 border-t border-black/8 pt-3.5">
          <button
            type="button"
            onclick={() => (showCreate = false)}
            class="rounded-xl border border-black/15 px-4 py-2 text-xs font-semibold text-[#0F2A24] hover:bg-black/5 cursor-pointer"
          >
            Batal
          </button>
          <button
            type="submit"
            disabled={selectedBookingIds.length === 0}
            class="rounded-xl bg-[#0F2A24] px-5 py-2 text-xs font-semibold text-white hover:bg-[#19453B] disabled:opacity-50 cursor-pointer"
          >
            Terbitkan Invoice
          </button>
        </div>
      </form>
    </div>
  </div>
{/if}

{#if payInv}
  <div class="fixed inset-0 z-[400] flex items-center justify-center bg-black/60 p-4 backdrop-blur-sm">
    <div class="w-full max-w-md rounded-2xl border border-black/10 bg-white p-6 shadow-2xl space-y-4">
      <h2 class="font-display text-2xl font-bold text-[#0F2A24]">Pembayaran {payInv.invoice_number}</h2>
      <form onsubmit={submitPay} class="space-y-3.5">
        <div>
          <label for="ip-amt" class="mb-1 block text-xs font-semibold text-black/60">Nominal</label>
          <input
            id="ip-amt"
            type="number"
            min="1"
            bind:value={payAmount}
            required
            class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
          />
        </div>
        <div>
          <label for="ip-mth" class="mb-1 block text-xs font-semibold text-black/60">Metode</label>
          <select
            id="ip-mth"
            bind:value={payMethod}
            class="w-full rounded-xl border border-black/15 bg-white px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
          >
            <option value="transfer">Transfer Bank</option>
            <option value="cash">Tunai</option>
            <option value="qris">QRIS</option>
          </select>
        </div>
        <div>
          <label for="ip-ref" class="mb-1 block text-xs font-semibold text-black/60">Referensi</label>
          <input
            id="ip-ref"
            type="text"
            bind:value={payRef}
            placeholder="No. bukti transfer…"
            class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
          />
        </div>
        {#if payErr}
          <p class="rounded-lg bg-red-50 px-3 py-2 text-xs font-medium text-red-700">{payErr}</p>
        {/if}
        <div class="flex justify-end gap-2 border-t border-black/8 pt-3.5">
          <button
            type="button"
            onclick={() => (payInv = null)}
            class="rounded-xl border border-black/15 px-4 py-2 text-xs font-semibold text-[#0F2A24] hover:bg-black/5 cursor-pointer"
          >
            Batal
          </button>
          <button
            type="submit"
            class="rounded-xl bg-[#D96B27] px-5 py-2 text-xs font-semibold text-white hover:bg-[#bf581a] cursor-pointer"
          >
            Catat Lunas
          </button>
        </div>
      </form>
    </div>
  </div>
{/if}

<PdfPreviewModal url={pdfUrl} title="Invoice Korporat" onClose={() => (pdfUrl = '')} />
