<script lang="ts">
  import { onMount } from 'svelte';
  import { api, type Pool } from '../../lib/api';
  import { formatDateID, formatIDR, todayISO } from '../../lib/format';
  import CashflowChart from '../../components/CashflowChart.svelte';
  import PdfPreviewModal from '../../components/PdfPreviewModal.svelte';

  let pools = $state<Pool[]>([]);
  let fromDate = $state(todayISO().slice(0, 8) + '01');
  let toDate = $state(todayISO());
  let poolId = $state('');
  let report = $state<any>(null);
  let loading = $state(true);
  let pdfUrl = $state('');

  onMount(async () => {
    const pRes = await api.get<{ pools: Pool[] }>('/api/admin/pools');
    pools = pRes.pools || [];
    await loadReport();
  });

  async function loadReport(e?: Event) {
    if (e) e.preventDefault();
    loading = true;
    try {
      const qs = new URLSearchParams({ from: fromDate, to: toDate });
      if (poolId) qs.set('pool_id', poolId);
      const res = await api.get<{ report: any }>(`/api/admin/finance/report?${qs.toString()}`);
      report = res.report;
    } finally {
      loading = false;
    }
  }

  const queryStr = $derived.by(() => {
    const qs = new URLSearchParams({ from: fromDate, to: toDate });
    if (poolId) qs.set('pool_id', poolId);
    return qs.toString();
  });
</script>

<div class="space-y-6">
  <div class="flex flex-col gap-4 border-b border-black/8 pb-5 sm:flex-row sm:items-end sm:justify-between">
    <div>
      <p class="text-[11px] font-bold uppercase tracking-widest text-[#D96B27]">Analitik &amp; Akuntansi</p>
      <h1 class="mt-1 font-display text-3xl font-bold text-[#0F2A24]">Laporan Keuangan &amp; Okupansi</h1>
      <p class="mt-1 text-sm text-black/55">
        Laba rugi perjalanan, arus kas harian, tingkat keterisian kursi, serta piutang korporat.
      </p>
    </div>
    <div class="flex flex-wrap gap-2">
      <a
        href={`/api/admin/finance/export?${queryStr}`}
        class="rounded-xl border border-black/15 bg-white px-4 py-2.5 text-xs font-semibold text-[#0F2A24] no-underline transition-colors hover:bg-black/5"
      >
        Ekspor CSV
      </a>
      <button
        type="button"
        onclick={() => (pdfUrl = `/api/admin/finance/pdf?${queryStr}`)}
        class="rounded-xl bg-[#0F2A24] px-4 py-2.5 text-xs font-semibold text-white transition-colors hover:bg-[#19453B] cursor-pointer"
      >
        Cetak Laporan PDF
      </button>
    </div>
  </div>

  <form
    onsubmit={loadReport}
    class="grid grid-cols-1 items-end gap-3 rounded-2xl border border-black/8 bg-white p-4 shadow-xs sm:grid-cols-12"
  >
    <div class="sm:col-span-3">
      <label for="fin-from" class="mb-1 block text-xs font-semibold text-black/55">Dari tanggal</label>
      <input
        id="fin-from"
        type="date"
        bind:value={fromDate}
        class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
      />
    </div>
    <div class="sm:col-span-3">
      <label for="fin-to" class="mb-1 block text-xs font-semibold text-black/55">Sampai tanggal</label>
      <input
        id="fin-to"
        type="date"
        bind:value={toDate}
        class="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
      />
    </div>
    <div class="sm:col-span-4">
      <label for="fin-pool" class="mb-1 block text-xs font-semibold text-black/55">Filter pool asal</label>
      <select
        id="fin-pool"
        bind:value={poolId}
        class="w-full rounded-xl border border-black/15 bg-white px-3.5 py-2 text-sm outline-none focus:border-[#0F2A24]"
      >
        <option value="">Semua pool</option>
        {#each pools as p}
          <option value={String(p.id)}>{p.name}</option>
        {/each}
      </select>
    </div>
    <div class="sm:col-span-2">
      <button
        type="submit"
        class="min-h-[38px] w-full rounded-xl bg-[#0F2A24] px-4 py-2 text-xs font-semibold text-white transition-colors hover:bg-[#19453B] cursor-pointer"
      >
        Tampilkan
      </button>
    </div>
  </form>

  {#if loading}
    <div class="rounded-2xl border border-black/8 bg-white p-8 text-center text-sm text-black/45">
      Menghitung laporan keuangan…
    </div>
  {:else if report}
    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
      <div class="rounded-2xl border border-black/8 bg-white p-5 shadow-xs">
        <p class="text-[11px] font-bold uppercase tracking-wider text-black/45">Omzet Penjualan Tiket</p>
        <p class="mt-2 font-display text-3xl font-bold text-[#0F2A24] tabular-nums">{formatIDR(report.total_revenue)}</p>
        <p class="mt-1.5 text-xs text-black/55 tabular-nums">
          {report.total_passengers} penumpang ({report.total_bookings} transaksi)
        </p>
      </div>
      <div class="rounded-2xl border border-black/8 bg-white p-5 shadow-xs">
        <p class="text-[11px] font-bold uppercase tracking-wider text-black/45">Total Biaya Operasional</p>
        <p class="mt-2 font-display text-3xl font-bold text-[#0F2A24] tabular-nums">{formatIDR(report.total_expenses)}</p>
        <p class="mt-1.5 text-xs text-black/55 tabular-nums">
          Kas masuk {formatIDR(report.total_cash_in)}
        </p>
      </div>
      <div class="rounded-2xl border border-black/8 bg-white p-5 shadow-xs">
        <p class="text-[11px] font-bold uppercase tracking-wider text-black/45">Laba Bersih</p>
        <p class="mt-2 font-display text-3xl font-bold text-[#D96B27] tabular-nums">{formatIDR(report.net_profit)}</p>
        <p class="mt-1.5 text-xs text-black/55 tabular-nums">
          Margin {report.profit_margin_percent}%
        </p>
      </div>
      <div class="rounded-2xl border border-black/8 bg-white p-5 shadow-xs">
        <p class="text-[11px] font-bold uppercase tracking-wider text-black/45">Okupansi &amp; Piutang</p>
        <p class="mt-2 font-display text-3xl font-bold text-[#0F2A24] tabular-nums">{report.occupancy_percent}%</p>
        <p class="mt-1.5 text-xs text-black/55 tabular-nums">
          Piutang terbuka {formatIDR(report.total_receivables)}
        </p>
      </div>
    </div>

    <div class="grid grid-cols-1 gap-6 lg:grid-cols-12">
      <div class="rounded-2xl border border-black/8 bg-white p-6 shadow-xs lg:col-span-6">
        <h2 class="mb-4 font-display text-xl font-bold text-[#0F2A24]">Arus Kas Periode Berjalan</h2>
        <CashflowChart data={report.cashflow_timeline || []} />
      </div>

      <div class="rounded-2xl border border-black/8 bg-white p-6 shadow-xs lg:col-span-6 space-y-4">
        <h2 class="font-display text-xl font-bold text-[#0F2A24]">Rincian Pendapatan &amp; Biaya</h2>
        <div class="divide-y divide-black/6 space-y-2">
          {#each report.revenue_by_pool || [] as rp}
            <div class="flex items-center justify-between pt-2.5 text-sm">
              <span class="font-medium text-[#0F2A24]">Pool {rp.label} <span class="text-xs text-black/45">({rp.count} tiket)</span></span>
              <span class="font-semibold tabular-nums text-[#0F2A24]">{formatIDR(rp.total)}</span>
            </div>
          {/each}
          {#each report.expenses_by_category || [] as ex}
            <div class="flex items-center justify-between pt-2.5 text-sm text-red-700">
              <span>Biaya: {ex.label}</span>
              <span class="font-semibold tabular-nums">-{formatIDR(ex.total)}</span>
            </div>
          {/each}
          {#if (report.revenue_by_pool || []).length === 0 && (report.expenses_by_category || []).length === 0}
            <p class="pt-2 text-sm text-black/45">Belum ada rincian pendapatan atau biaya pada rentang tanggal ini.</p>
          {/if}
        </div>
      </div>
    </div>

    {#if (report.receivables || []).length > 0}
      <div class="overflow-hidden rounded-2xl border border-black/8 bg-white p-6 shadow-xs space-y-3">
        <h2 class="font-display text-xl font-bold text-[#0F2A24]">Daftar Piutang Terbuka</h2>
        <div class="overflow-x-auto">
          <table class="w-full border-collapse text-left text-sm">
            <thead>
              <tr class="border-b border-black/8 text-[11px] font-bold uppercase tracking-wider text-black/50">
                <th class="py-2.5 pr-3">Dokumen</th>
                <th class="py-2.5 pr-3">Pihak</th>
                <th class="py-2.5 pr-3">Jatuh Tempo</th>
                <th class="py-2.5 text-right">Sisa Tagihan</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-black/6">
              {#each report.receivables as r}
                <tr>
                  <td class="py-3 pr-3 font-mono text-xs font-semibold text-[#0F2A24]">{r.document_number}</td>
                  <td class="py-3 pr-3 font-medium text-[#0F2A24]">{r.party_name}</td>
                  <td class="py-3 pr-3 text-xs text-black/55">{formatDateID(r.due_date)}</td>
                  <td class="py-3 text-right font-semibold tabular-nums text-[#D96B27]">{formatIDR(r.remaining_amount)}</td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      </div>
    {/if}
  {/if}
</div>

<PdfPreviewModal url={pdfUrl} title="Laporan Keuangan Lintas" onClose={() => (pdfUrl = '')} />
