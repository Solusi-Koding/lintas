<script lang="ts">
  import { onMount } from 'svelte';
  import { TrendingUp, Wallet, Users, Armchair, Bus, Ticket, Plus, ArrowRight, FileText } from '@lucide/svelte';
  import { api, type Booking, type Schedule } from '../../lib/api';
  import { BOOKING_STATUS_MAP, formatIDR, SCHEDULE_STATUS_MAP } from '../../lib/format';
  import { navigate } from '../../lib/router.svelte';
  import CashflowChart from '../../components/CashflowChart.svelte';
  import PdfPreviewModal from '../../components/PdfPreviewModal.svelte';

  let loading = $state(true);
  let kpi = $state<any>({});
  let todaySchedules = $state<Schedule[]>([]);
  let recentBookings = $state<Booking[]>([]);
  let cashflow = $state<any[]>([]);
  let revByClass = $state<any[]>([]);
  let pdfUrl = $state('');

  onMount(async () => {
    try {
      const res = await api.get<any>('/api/admin/dashboard');
      kpi = res.kpi || {};
      todaySchedules = res.today_schedules || [];
      recentBookings = res.recent_bookings || [];
      cashflow = res.cashflow_timeline || [];
      revByClass = res.revenue_by_class || [];
    } finally {
      loading = false;
    }
  });
</script>

<div class="space-y-6">
  <div class="flex flex-wrap items-center justify-between gap-4">
    <div>
      <div class="text-xs font-semibold uppercase tracking-wider text-[#D96B27]">Ringkasan Utama</div>
      <h1 class="text-2xl sm:text-3xl font-bold text-[#0F2A24] mt-0.5">Operasional Shuttle &amp; Keuangan</h1>
    </div>
    <div class="flex items-center gap-2.5">
      <button
        type="button"
        onclick={() => navigate('/admin/schedules')}
        class="px-4 py-2 rounded-xl border border-[#DFDBD2] bg-white hover:border-[#0F2A24] text-sm font-semibold text-[#0F2A24] cursor-pointer"
      >
        Kelola Jadwal
      </button>
      <button
        type="button"
        onclick={() => navigate('/admin/bookings')}
        class="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-[#D96B27] hover:bg-[#B85214] text-white text-sm font-semibold shadow-xs cursor-pointer"
      >
        <Plus class="w-4 h-4" /> Tiket Loket Baru
      </button>
    </div>
  </div>

  {#if loading}
    <div class="bg-white rounded-2xl border border-[#DFDBD2] p-8 text-sm text-[#445B55]">Memuat ringkasan dashboard…</div>
  {:else}
    <!-- KPI Row -->
    <div class="grid sm:grid-cols-2 lg:grid-cols-4 gap-4">
      <div class="bg-[#0F2A24] text-white rounded-2xl border border-[#19453B] p-5">
        <div class="flex items-center justify-between">
          <span class="text-[11px] font-mono text-emerald-200/70 uppercase">Omzet Bulan Ini</span>
          <TrendingUp class="w-4 h-4 text-emerald-400" />
        </div>
        <div class="text-2xl font-extrabold font-display mt-2 tabular-nums">{formatIDR(kpi.month_revenue)}</div>
        <div class="text-xs font-mono text-emerald-100/75 mt-1.5">
          Kas masuk: <span class="text-emerald-300 font-semibold">{formatIDR(kpi.month_cash_in)}</span>
        </div>
      </div>

      <div class="bg-white rounded-2xl border border-[#DFDBD2] p-5">
        <div class="flex items-center justify-between">
          <span class="text-[11px] font-mono text-[#445B55] uppercase">Laba Bersih</span>
          <Wallet class="w-4 h-4 text-[#D96B27]" />
        </div>
        <div class="text-2xl font-extrabold font-display tabular-nums mt-2 {kpi.month_net_profit >= 0 ? 'text-emerald-700' : 'text-rose-700'}">
          {formatIDR(kpi.month_net_profit)}
        </div>
        <div class="text-xs font-mono text-[#445B55] mt-1.5">
          Margin {kpi.profit_margin}% &bull; Biaya {formatIDR(kpi.month_expenses)}
        </div>
      </div>

      <div class="bg-white rounded-2xl border border-[#DFDBD2] p-5">
        <div class="flex items-center justify-between">
          <span class="text-[11px] font-mono text-[#445B55] uppercase">Okupansi Kursi</span>
          <Armchair class="w-4 h-4 text-[#D96B27]" />
        </div>
        <div class="text-2xl font-extrabold font-display text-[#0F2A24] tabular-nums mt-2">{kpi.occupancy_percent ?? 0}%</div>
        <div class="text-xs font-mono text-[#445B55] mt-1.5">
          Piutang: {formatIDR(kpi.total_receivables)}
        </div>
      </div>

      <div class="bg-white rounded-2xl border border-[#DFDBD2] p-5">
        <div class="flex items-center justify-between">
          <span class="text-[11px] font-mono text-[#445B55] uppercase">Penumpang Hari Ini</span>
          <Users class="w-4 h-4 text-[#D96B27]" />
        </div>
        <div class="text-2xl font-extrabold font-display text-[#0F2A24] tabular-nums mt-2">{kpi.today_passengers ?? 0} Orang</div>
        <div class="text-xs font-mono text-[#445B55] mt-1.5">
          {kpi.active_trips_today ?? 0} trip aktif &bull; {kpi.today_bookings ?? 0} booking
        </div>
      </div>
    </div>

    <!-- Today Schedules + Cashflow -->
    <div class="grid lg:grid-cols-12 gap-6">
      <div class="lg:col-span-7 bg-white rounded-2xl border border-[#DFDBD2] p-6 space-y-4">
        <div class="flex items-center justify-between border-b border-[#EFECE5] pb-3">
          <h2 class="font-bold text-[#0F2A24] flex items-center gap-2">
            <Bus class="w-4 h-4 text-[#D96B27]" /> Jadwal Keberangkatan Hari Ini
          </h2>
          <button
            type="button"
            onclick={() => navigate('/admin/schedules')}
            class="text-xs font-mono font-semibold text-[#D96B27] hover:underline bg-transparent border-0 cursor-pointer"
          >
            Semua Jadwal &rarr;
          </button>
        </div>

        {#if todaySchedules.length === 0}
          <p class="text-sm text-[#445B55] py-6">Tidak ada jadwal keberangkatan hari ini.</p>
        {:else}
          <div class="divide-y divide-[#EFECE5]">
            {#each todaySchedules as s}
              {@const st = SCHEDULE_STATUS_MAP[s.status] || { label: s.status, cls: '' }}
              {@const occPct = s.total_seats > 0 ? Math.round((s.booked_seats / s.total_seats) * 100) : 0}
              <div class="py-3.5 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
                <div>
                  <div class="flex items-center gap-2.5">
                    <span class="font-mono text-sm font-bold text-[#0F2A24] bg-[#FAF8F4] border border-[#DFDBD2] px-2 py-0.5 rounded-lg tabular-nums">
                      {s.departure_time}
                    </span>
                    <span class="font-bold text-sm text-[#0F2A24]">
                      {s.origin_pool_code} &rarr; {s.destination_pool_code}
                    </span>
                    <span class={`border px-2 py-0.5 rounded-full text-[11px] font-semibold ${st.cls}`}>{st.label}</span>
                  </div>
                  <p class="text-xs text-[#445B55] mt-1">
                    {s.fleet_class_name} {s.vehicle_plate ? `• ${s.vehicle_plate}` : ''} {s.driver_name ? `• ${s.driver_name}` : ''}
                  </p>
                </div>

                <div class="flex items-center gap-3">
                  <div class="w-28">
                    <div class="flex justify-between text-[11px] font-mono text-[#445B55] mb-1">
                      <span>{s.booked_seats}/{s.total_seats} kursi</span>
                      <span>{occPct}%</span>
                    </div>
                    <div class="h-1.5 rounded-full bg-[#EFECE5] overflow-hidden">
                      <div class="h-full bg-[#D96B27] rounded-full" style={`width: ${occPct}%`}></div>
                    </div>
                  </div>
                  <button
                    type="button"
                    onclick={() => (pdfUrl = `/api/admin/schedules/${s.id}/manifest-pdf`)}
                    class="px-3 py-1.5 rounded-lg border border-[#DFDBD2] hover:border-[#0F2A24] text-xs font-semibold inline-flex items-center gap-1 cursor-pointer bg-white"
                  >
                    <FileText class="w-3.5 h-3.5 text-[#D96B27]" /> Manifest
                  </button>
                </div>
              </div>
            {/each}
          </div>
        {/if}
      </div>

      <div class="lg:col-span-5 space-y-5">
        <div class="bg-white rounded-2xl border border-[#DFDBD2] p-6">
          <div class="flex items-center justify-between mb-3">
            <h2 class="font-bold text-[#0F2A24]">Arus Kas Harian</h2>
            <button
              type="button"
              onclick={() => navigate('/admin/finance')}
              class="text-xs font-mono font-semibold text-[#D96B27] hover:underline bg-transparent border-0 cursor-pointer"
            >
              Detail &rarr;
            </button>
          </div>
          <CashflowChart data={cashflow} />
        </div>

        <div class="bg-white rounded-2xl border border-[#DFDBD2] p-5 space-y-3">
          <h2 class="font-bold text-[#0F2A24] text-sm">Omzet per Kelas Kabin</h2>
          {#if revByClass.length === 0}
            <p class="text-xs text-[#445B55]">Belum ada data pendapatan.</p>
          {:else}
            <div class="space-y-2">
              {#each revByClass as item}
                <div class="flex items-center justify-between text-xs py-1.5 border-b border-[#EFECE5] last:border-0">
                  <span class="font-medium text-[#445B55]">{item.label} ({item.count} transaksi)</span>
                  <span class="font-mono font-bold text-[#0F2A24] tabular-nums">{formatIDR(item.total)}</span>
                </div>
              {/each}
            </div>
          {/if}
        </div>
      </div>
    </div>

    <!-- Recent Bookings -->
    <div class="bg-white rounded-2xl border border-[#DFDBD2] overflow-hidden">
      <div class="px-5 py-4 border-b border-[#EFECE5] flex items-center justify-between">
        <h2 class="font-bold text-[#0F2A24] flex items-center gap-2">
          <Ticket class="w-4 h-4 text-[#D96B27]" /> Pemesanan Tiket Terbaru
        </h2>
        <button
          type="button"
          onclick={() => navigate('/admin/bookings')}
          class="text-xs font-mono font-semibold text-[#D96B27] hover:underline inline-flex items-center gap-1 bg-transparent border-0 cursor-pointer"
        >
          SEMUA TIKET <ArrowRight class="w-3.5 h-3.5" />
        </button>
      </div>
      <div class="overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="bg-[#FAF8F4] text-[11px] font-mono text-[#445B55] uppercase border-b border-[#DFDBD2]">
            <tr>
              <th class="text-left px-4 py-3">Kode</th>
              <th class="text-left px-4 py-3">Penumpang</th>
              <th class="text-left px-4 py-3">Rute &amp; Jadwal</th>
              <th class="text-left px-4 py-3">Kursi</th>
              <th class="text-right px-4 py-3">Total</th>
              <th class="text-left px-4 py-3">Status</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-[#EFECE5]">
            {#each recentBookings as b}
              {@const st = BOOKING_STATUS_MAP[b.status] || { label: b.status, cls: '' }}
              <tr class="hover:bg-[#FAF8F4]/70">
                <td class="px-4 py-3 font-mono font-bold text-[#0F2A24] text-xs">{b.booking_code}</td>
                <td class="px-4 py-3">
                  <div class="font-semibold text-[#0F2A24]">{b.passenger_name}</div>
                  <div class="text-xs text-[#445B55]">{b.passenger_phone}</div>
                </td>
                <td class="px-4 py-3 text-xs text-[#445B55] font-medium">
                  {b.origin_pool_code} &rarr; {b.destination_pool_code} ({b.departure_date} {b.departure_time})
                </td>
                <td class="px-4 py-3 font-mono text-xs font-bold">{b.seat_numbers}</td>
                <td class="px-4 py-3 text-right font-mono font-bold text-[#0F2A24] tabular-nums">{formatIDR(b.total_amount)}</td>
                <td class="px-4 py-3"><span class={`px-2.5 py-0.5 rounded-full text-xs font-semibold border ${st.cls}`}>{st.label}</span></td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    </div>
  {/if}
</div>

<PdfPreviewModal url={pdfUrl} title="Manifest Keberangkatan" onClose={() => (pdfUrl = '')} />
