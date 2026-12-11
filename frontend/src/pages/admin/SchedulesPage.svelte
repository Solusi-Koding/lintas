<script lang="ts">
  import { onMount } from 'svelte';
  import { CalendarClock, Plus, Sparkles, Printer, Armchair, X, CheckCircle2, Trash2 } from '@lucide/svelte';
  import {
    api,
    type BookingSeat,
    type Driver,
    type PageMeta,
    type Pool,
    type RouteItem,
    type Schedule,
    type Vehicle,
  } from '../../lib/api';
  import { formatDateID, formatIDR, SCHEDULE_STATUS_MAP, todayISO } from '../../lib/format';
  import Pagination from '../../components/Pagination.svelte';
  import SeatMap from '../../components/SeatMap.svelte';
  import PdfPreviewModal from '../../components/PdfPreviewModal.svelte';

  let schedules = $state<Schedule[]>([]);
  let meta = $state<PageMeta>({ page: 1, per_page: 20, total: 0, last_page: 1 });
  let routes = $state<RouteItem[]>([]);
  let vehicles = $state<Vehicle[]>([]);
  let drivers = $state<Driver[]>([]);
  let pools = $state<Pool[]>([]);

  let loading = $state(true);
  let dateFilter = $state('');
  let statusFilter = $state('');
  let poolFilter = $state('');
  let search = $state('');

  let showModal = $state(false);
  let editingId = $state<number | null>(null);
  let form = $state({
    route_id: '',
    vehicle_id: '',
    driver_id: '',
    departure_date: todayISO(),
    departure_time: '08:00',
    price: 0,
    status: 'scheduled',
    notes: '',
  });
  let formError = $state('');
  let saving = $state(false);

  let showBatchModal = $state(false);
  let batchForm = $state({
    route_id: '',
    start_date: todayISO(),
    days: 7,
    times_text: '07:00, 10:00, 14:00, 17:30',
    vehicle_id: '',
    driver_id: '',
    price: 0,
  });
  let batchError = $state('');
  let generating = $state(false);

  let manifestSchedule = $state<Schedule | null>(null);
  let manifestSeats = $state<BookingSeat[]>([]);
  let highlightedSeat = $state('');
  let loadingManifest = $state(false);
  let pageError = $state('');
  let manifestError = $state('');

  let pdfUrl = $state('');

  const seatDetailsMap = $derived.by(() => {
    const m: Record<string, BookingSeat> = {};
    for (const s of manifestSeats) {
      m[s.seat_number.toUpperCase()] = s;
    }
    return m;
  });

  onMount(async () => {
    const [rtRes, vehRes, drvRes, poolRes] = await Promise.all([
      api.get<{ routes: RouteItem[] }>('/api/admin/routes'),
      api.get<{ vehicles: Vehicle[] }>('/api/admin/vehicles'),
      api.get<{ drivers: Driver[] }>('/api/admin/drivers'),
      api.get<{ pools: Pool[] }>('/api/admin/pools'),
    ]);
    routes = rtRes.routes || [];
    vehicles = vehRes.vehicles || [];
    drivers = drvRes.drivers || [];
    pools = poolRes.pools || [];
    await loadSchedules(1);
  });

  async function loadSchedules(page = 1) {
    loading = true;
    try {
      const qs = new URLSearchParams({ page: String(page), per_page: '20' });
      if (dateFilter) qs.set('date', dateFilter);
      if (statusFilter) qs.set('status', statusFilter);
      if (poolFilter) qs.set('origin_pool_id', poolFilter);
      if (search.trim()) qs.set('search', search.trim());

      const res = await api.get<{ schedules: Schedule[]; meta: PageMeta }>(`/api/admin/schedules?${qs.toString()}`);
      schedules = res.schedules || [];
      meta = res.meta;
    } finally {
      loading = false;
    }
  }

  function openCreate() {
    editingId = null;
    const firstRoute = routes[0];
    form = {
      route_id: firstRoute ? String(firstRoute.id) : '',
      vehicle_id: '',
      driver_id: '',
      departure_date: dateFilter || todayISO(),
      departure_time: '08:00',
      price: firstRoute ? firstRoute.base_price : 0,
      status: 'scheduled',
      notes: '',
    };
    formError = '';
    showModal = true;
  }

  function openEdit(s: Schedule) {
    editingId = s.id;
    form = {
      route_id: String(s.route_id),
      vehicle_id: s.vehicle_id ? String(s.vehicle_id) : '',
      driver_id: s.driver_id ? String(s.driver_id) : '',
      departure_date: s.departure_date,
      departure_time: s.departure_time,
      price: s.price,
      status: s.status,
      notes: s.notes || '',
    };
    formError = '';
    showModal = true;
  }

  function onRouteSelect() {
    const rt = routes.find((r) => String(r.id) === form.route_id);
    if (rt && !editingId) {
      form.price = rt.base_price;
    }
  }

  async function saveSchedule(e: Event) {
    e.preventDefault();
    saving = true;
    formError = '';
    try {
      const payload = {
        route_id: Number(form.route_id),
        vehicle_id: form.vehicle_id ? Number(form.vehicle_id) : null,
        driver_id: form.driver_id ? Number(form.driver_id) : null,
        departure_date: form.departure_date,
        departure_time: form.departure_time,
        price: Number(form.price),
        status: form.status,
        notes: form.notes,
      };
      if (editingId) {
        await api.put(`/api/admin/schedules/${editingId}`, payload);
      } else {
        await api.post('/api/admin/schedules', payload);
      }
      showModal = false;
      await loadSchedules(meta.page);
    } catch (err: any) {
      formError = err?.message || 'Gagal menyimpan jadwal.';
    } finally {
      saving = false;
    }
  }

  async function deleteSchedule(id: number) {
    try {
      await api.del(`/api/admin/schedules/${id}`);
      showModal = false;
      await loadSchedules(meta.page);
    } catch (err: any) {
      formError = err?.message || 'Jadwal tidak dapat dihapus.';
    }
  }

  async function runBatchGenerate(e: Event) {
    e.preventDefault();
    generating = true;
    batchError = '';
    try {
      const times = batchForm.times_text
        .split(',')
        .map((t) => t.trim())
        .filter(Boolean);
      await api.post('/api/admin/schedules/generate', {
        route_id: Number(batchForm.route_id),
        start_date: batchForm.start_date,
        days: Number(batchForm.days),
        times,
        vehicle_id: batchForm.vehicle_id ? Number(batchForm.vehicle_id) : null,
        driver_id: batchForm.driver_id ? Number(batchForm.driver_id) : null,
        price: Number(batchForm.price) || 0,
      });
      showBatchModal = false;
      await loadSchedules(1);
    } catch (err: any) {
      batchError = err?.message || 'Gagal generate jadwal.';
    } finally {
      generating = false;
    }
  }

  async function updateTripStatus(s: Schedule, status: string) {
    pageError = '';
    try {
      await api.post(`/api/admin/schedules/${s.id}/status`, { status });
      await loadSchedules(meta.page);
      if (manifestSchedule?.id === s.id) {
        await openManifest(s);
      }
    } catch (err: any) {
      pageError = err?.message || 'Gagal mengubah status jadwal.';
      await loadSchedules(meta.page);
    }
  }

  async function openManifest(s: Schedule) {
    loadingManifest = true;
    highlightedSeat = '';
    manifestError = '';
    manifestSchedule = s;
    try {
      const res = await api.get<{ schedule: Schedule; seats: BookingSeat[] }>(`/api/admin/schedules/${s.id}`);
      manifestSchedule = res.schedule;
      manifestSeats = res.seats || [];
    } finally {
      loadingManifest = false;
    }
  }

  async function markBookingStatus(bookingId: number, status: string) {
    manifestError = '';
    try {
      await api.post(`/api/admin/bookings/${bookingId}/status`, { status });
      if (manifestSchedule) {
        await openManifest(manifestSchedule);
      }
      await loadSchedules(meta.page);
    } catch (err: any) {
      manifestError = err?.message || 'Gagal memperbarui status penumpang.';
    }
  }
</script>

<div class="space-y-6">
  <div class="flex flex-wrap items-center justify-between gap-4">
    <div>
      <div class="text-xs font-semibold uppercase tracking-wider text-[#D96B27]">Dispatch &amp; Manifest</div>
      <h1 class="text-2xl sm:text-3xl font-bold text-[#0F2A24] mt-0.5">Jadwal Keberangkatan</h1>
    </div>
    <div class="flex flex-wrap gap-2.5">
      <button
        type="button"
        onclick={() => {
          batchForm.route_id = routes[0] ? String(routes[0].id) : '';
          batchForm.price = routes[0] ? routes[0].base_price : 0;
          batchError = '';
          showBatchModal = true;
        }}
        class="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl border border-[#DFDBD2] bg-white hover:border-[#0F2A24] text-sm font-semibold text-[#0F2A24] cursor-pointer"
      >
        <Sparkles class="w-4 h-4 text-[#D96B27]" /> Generate Massal
      </button>
      <button
        type="button"
        onclick={openCreate}
        class="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-[#D96B27] hover:bg-[#B85214] text-white text-sm font-semibold shadow-xs cursor-pointer"
      >
        <Plus class="w-4 h-4" /> Jadwal Baru
      </button>
    </div>
  </div>

  {#if pageError}
    <div class="rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-xs font-semibold text-rose-700">
      {pageError}
    </div>
  {/if}

  <!-- Filter Bar -->
  <form
    onsubmit={(e) => {
      e.preventDefault();
      loadSchedules(1);
    }}
    class="grid grid-cols-1 gap-3 sm:grid-cols-12 rounded-2xl border border-[#DFDBD2] bg-white p-4 shadow-2xs"
  >
    <input
      type="text"
      bind:value={search}
      placeholder="Cari kode trip, kota, plat armada, atau pengemudi…"
      class="sm:col-span-4 rounded-xl border border-[#DFDBD2] bg-[#FAF8F4] px-3.5 py-2.5 text-sm focus:border-[#0F2A24] focus:bg-white focus:outline-none"
    />
    <input
      type="date"
      bind:value={dateFilter}
      class="sm:col-span-2 rounded-xl border border-[#DFDBD2] bg-[#FAF8F4] px-3 py-2.5 text-sm"
    />
    <select bind:value={poolFilter} class="sm:col-span-2 rounded-xl border border-[#DFDBD2] bg-[#FAF8F4] px-3 py-2.5 text-sm">
      <option value="">Semua Pool Asal</option>
      {#each pools as p}
        <option value={String(p.id)}>{p.city} ({p.code})</option>
      {/each}
    </select>
    <select bind:value={statusFilter} class="sm:col-span-2 rounded-xl border border-[#DFDBD2] bg-[#FAF8F4] px-3 py-2.5 text-sm">
      <option value="">Semua Status</option>
      <option value="scheduled">Terjadwal</option>
      <option value="boarding">Boarding</option>
      <option value="departed">Berangkat</option>
      <option value="arrived">Tiba</option>
      <option value="cancelled">Dibatalkan</option>
    </select>
    <button type="submit" class="sm:col-span-2 rounded-xl bg-[#0F2A24] hover:bg-[#163B32] text-white px-4 py-2.5 text-sm font-semibold cursor-pointer">
      Terapkan
    </button>
  </form>

  <!-- Table -->
  <div class="rounded-2xl border border-[#DFDBD2] bg-white overflow-hidden shadow-xs">
    {#if loading}
      <p class="p-8 text-sm text-[#445B55]">Memuat jadwal…</p>
    {:else if schedules.length === 0}
      <p class="p-8 text-sm text-[#445B55]">Tidak ada jadwal ditemukan.</p>
    {:else}
      <div class="overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="bg-[#FAF8F4] text-[11px] font-mono text-[#445B55] uppercase border-b border-[#DFDBD2]">
            <tr>
              <th class="text-left px-4 py-3">Trip &amp; Waktu</th>
              <th class="text-left px-4 py-3">Koridor</th>
              <th class="text-left px-4 py-3">Kelas &amp; Armada</th>
              <th class="text-right px-4 py-3">Tarif</th>
              <th class="text-left px-4 py-3">Okupansi</th>
              <th class="text-left px-4 py-3">Status</th>
              <th class="text-right px-4 py-3">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-[#EFECE5]">
            {#each schedules as s}
              {@const st = SCHEDULE_STATUS_MAP[s.status] || { label: s.status, cls: '' }}
              {@const occPct = s.total_seats > 0 ? Math.round((s.booked_seats / s.total_seats) * 100) : 0}
              <tr class="hover:bg-[#FAF8F4]/70">
                <td class="px-4 py-3.5">
                  <div class="font-mono text-xs font-bold text-[#0F2A24]">{s.schedule_code}</div>
                  <div class="text-xs text-[#445B55] tabular-nums mt-0.5">
                    {formatDateID(s.departure_date)} &bull; <strong class="text-[#0F2A24]">{s.departure_time}</strong>
                  </div>
                </td>
                <td class="px-4 py-3.5">
                  <div class="font-bold text-[#0F2A24]">{s.origin_city} &rarr; {s.destination_city}</div>
                  <div class="text-xs text-[#445B55]">
                    {s.origin_pool_code} ke {s.destination_pool_code} ({s.boarding_gate})
                  </div>
                </td>
                <td class="px-4 py-3.5 text-xs">
                  <div class="font-semibold text-[#0F2A24]">{s.fleet_class_name}</div>
                  <div class="text-[#445B55]">
                    {s.vehicle_plate || 'Unit belum dipilih'} {s.driver_name ? `• ${s.driver_name}` : ''}
                  </div>
                </td>
                <td class="px-4 py-3.5 text-right font-mono font-bold text-[#0F2A24] tabular-nums">{formatIDR(s.price)}</td>
                <td class="px-4 py-3.5">
                  <div class="w-24">
                    <div class="flex justify-between text-[11px] font-mono text-[#445B55] mb-1">
                      <span class="font-bold text-[#0F2A24]">{s.booked_seats}/{s.total_seats}</span>
                      <span>{occPct}%</span>
                    </div>
                    <div class="h-1.5 rounded-full bg-[#EFECE5] overflow-hidden">
                      <div class="h-full bg-[#D96B27] rounded-full" style={`width: ${occPct}%`}></div>
                    </div>
                  </div>
                </td>
                <td class="px-4 py-3.5">
                  <select
                    value={s.status}
                    onchange={(e) => updateTripStatus(s, (e.currentTarget as HTMLSelectElement).value)}
                    class={`rounded-full border px-2.5 py-1 text-xs font-semibold ${st.cls}`}
                  >
                    <option value="scheduled">Terjadwal</option>
                    <option value="boarding">Boarding</option>
                    <option value="departed">Berangkat</option>
                    <option value="arrived">Tiba</option>
                    <option value="cancelled">Batal</option>
                  </select>
                </td>
                <td class="px-4 py-3.5 text-right space-x-1.5 whitespace-nowrap">
                  <button
                    type="button"
                    onclick={() => openManifest(s)}
                    class="inline-flex items-center gap-1 rounded-xl bg-[#0F2A24] hover:bg-[#D96B27] px-3 py-1.5 text-xs font-semibold text-white cursor-pointer transition-colors"
                  >
                    <Armchair class="w-3.5 h-3.5" /> Manifest
                  </button>
                  <button
                    type="button"
                    onclick={() => (pdfUrl = `/api/admin/schedules/${s.id}/manifest-pdf`)}
                    class="inline-flex items-center gap-1 rounded-xl border border-[#DFDBD2] bg-white hover:border-[#0F2A24] px-2.5 py-1.5 text-xs font-semibold cursor-pointer"
                  >
                    <Printer class="w-3.5 h-3.5" /> PDF
                  </button>
                  <button
                    type="button"
                    onclick={() => openEdit(s)}
                    class="rounded-xl border border-[#DFDBD2] bg-white hover:border-[#0F2A24] px-2.5 py-1.5 text-xs font-semibold cursor-pointer"
                  >
                    Edit
                  </button>
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
      <div class="px-4 pb-4">
        <Pagination {meta} onPageChange={(p) => loadSchedules(p)} />
      </div>
    {/if}
  </div>
</div>

<!-- Interactive Seat Manifest Modal -->
{#if manifestSchedule}
  <div class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
    <div class="max-h-[92vh] w-full max-w-4xl overflow-y-auto rounded-2xl border border-[#DFDBD2] bg-[#FAF8F4] shadow-2xl overflow-hidden">
      <div class="bg-[#0F2A24] text-white px-6 py-4 flex items-start justify-between gap-4">
        <div>
          <div class="text-xs font-mono uppercase text-[#E5A93C]">{manifestSchedule.schedule_code}</div>
          <h2 class="text-xl font-bold mt-0.5">
            {manifestSchedule.origin_pool_name} &rarr; {manifestSchedule.destination_pool_name}
          </h2>
          <p class="text-xs text-emerald-100/75 mt-0.5">
            {formatDateID(manifestSchedule.departure_date)} &bull; {manifestSchedule.departure_time} WIB &bull; {manifestSchedule.fleet_class_name}
          </p>
        </div>
        <div class="flex items-center gap-2">
          <button
            type="button"
            onclick={() => (pdfUrl = `/api/admin/schedules/${manifestSchedule!.id}/manifest-pdf`)}
            class="px-3.5 py-1.5 rounded-xl bg-[#D96B27] hover:bg-[#B85214] text-xs font-bold text-white inline-flex items-center gap-1.5 cursor-pointer"
          >
            <Printer class="w-3.5 h-3.5" /> Cetak Manifest PDF
          </button>
          <button
            type="button"
            onclick={() => (manifestSchedule = null)}
            class="p-1.5 rounded-lg bg-white/10 hover:bg-white/20 text-white cursor-pointer"
          >
            <X class="w-4 h-4" />
          </button>
        </div>
      </div>

      <div class="p-6">
        {#if loadingManifest}
          <p class="text-sm text-[#445B55] py-8 text-center">Memuat manifest kursi…</p>
        {:else}
          <div class="grid grid-cols-1 gap-6 md:grid-cols-12 items-start">
            <div class="md:col-span-5">
              <SeatMap
                seatLayoutJson={manifestSchedule.seat_layout}
                occupiedSeats={manifestSeats.map((s) => s.seat_number)}
                seatDetails={seatDetailsMap}
                onSeatInspect={(code, detail) => {
                  if (detail) {
                    highlightedSeat = code;
                  }
                }}
              />
            </div>

            <div class="md:col-span-7 space-y-3">
              <div class="flex items-center justify-between">
                <h3 class="font-bold text-base text-[#0F2A24]">
                  Daftar Penumpang ({manifestSeats.length}/{manifestSchedule.total_seats} Kursi Terisi)
                </h3>
                <span class="text-xs text-[#445B55]">Klik kursi di denah untuk menyorot</span>
              </div>

              {#if manifestError}
                <div class="rounded-xl border border-rose-200 bg-rose-50 px-4 py-2.5 text-xs font-semibold text-rose-700">
                  {manifestError}
                </div>
              {/if}

              {#if manifestSeats.length === 0}
                <div class="rounded-2xl bg-white border border-[#DFDBD2] p-6 text-sm text-[#445B55]">
                  Belum ada penumpang memesan jadwal keberangkatan ini.
                </div>
              {:else}
                <div class="space-y-2">
                  {#each manifestSeats as seat}
                    {@const isHi = highlightedSeat === seat.seat_number.toUpperCase()}
                    <div
                      class="rounded-xl bg-white border p-3.5 flex items-center justify-between gap-3 transition-all {isHi
                        ? 'border-2 border-[#D96B27] shadow-md'
                        : 'border-[#DFDBD2]'}"
                    >
                      <div class="flex items-center gap-3">
                        <span class="px-2.5 py-1.5 rounded-lg bg-[#0F2A24] text-white font-mono text-xs font-bold">
                          {seat.seat_number}
                        </span>
                        <div>
                          <div class="font-bold text-sm text-[#0F2A24]">{seat.passenger_name}</div>
                          <div class="text-xs text-[#445B55] font-mono">
                            {seat.booking_code} &bull; {seat.passenger_phone} &bull;
                            <span class={seat.payment_status === 'paid' ? 'text-emerald-700 font-semibold' : 'text-amber-700 font-semibold'}>
                              {seat.payment_status === 'paid' ? 'LUNAS' : 'BELUM LUNAS'}
                            </span>
                          </div>
                        </div>
                      </div>

                      <div>
                        {#if seat.status === 'reserved'}
                          <button
                            type="button"
                            onclick={() => markBookingStatus(seat.booking_id, 'checked_in')}
                            class="px-3 py-1.5 rounded-xl bg-[#D96B27] hover:bg-[#B85214] text-white text-xs font-bold cursor-pointer"
                          >
                            Check-In
                          </button>
                        {:else if seat.status === 'checked_in'}
                          <button
                            type="button"
                            onclick={() => markBookingStatus(seat.booking_id, 'boarded')}
                            class="px-3 py-1.5 rounded-xl bg-[#0F2A24] hover:bg-[#163B32] text-white text-xs font-bold cursor-pointer"
                          >
                            Naik Armada
                          </button>
                        {:else}
                          <span class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full bg-emerald-50 border border-emerald-200 text-emerald-800 text-xs font-semibold">
                            <CheckCircle2 class="w-3.5 h-3.5" /> {seat.status}
                          </span>
                        {/if}
                      </div>
                    </div>
                  {/each}
                </div>
              {/if}
            </div>
          </div>
        {/if}
      </div>
    </div>
  </div>
{/if}

<!-- Single Schedule Modal -->
{#if showModal}
  <div class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
    <div class="w-full max-w-lg rounded-2xl border border-[#DFDBD2] bg-white p-6 shadow-2xl space-y-4">
      <h2 class="text-xl font-bold text-[#0F2A24]">
        {editingId ? 'Ubah Jadwal Keberangkatan' : 'Tambah Jadwal Baru'}
      </h2>
      <form onsubmit={saveSchedule} class="space-y-3">
        <div>
          <label for="s-route" class="mb-1 block text-xs font-semibold text-[#445B55]">Rute &amp; Kelas Armada</label>
          <select id="s-route" bind:value={form.route_id} onchange={onRouteSelect} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2.5 text-sm" required>
            {#each routes as rt}
              <option value={String(rt.id)}>
                {rt.origin_city} ({rt.origin_pool_code}) &rarr; {rt.destination_city} ({rt.destination_pool_code}) — {rt.fleet_class_name}
              </option>
            {/each}
          </select>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label for="s-date" class="mb-1 block text-xs font-semibold text-[#445B55]">Tanggal Berangkat</label>
            <input id="s-date" type="date" bind:value={form.departure_date} required class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2.5 text-sm" />
          </div>
          <div>
            <label for="s-time" class="mb-1 block text-xs font-semibold text-[#445B55]">Jam Berangkat</label>
            <input id="s-time" type="time" bind:value={form.departure_time} required class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2.5 text-sm" />
          </div>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label for="s-veh" class="mb-1 block text-xs font-semibold text-[#445B55]">Unit Armada</label>
            <select id="s-veh" bind:value={form.vehicle_id} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2.5 text-sm">
              <option value="">-- Alokasi nanti --</option>
              {#each vehicles as v}
                <option value={String(v.id)}>{v.code} ({v.plate_number}) — {v.fleet_class_code}</option>
              {/each}
            </select>
          </div>
          <div>
            <label for="s-drv" class="mb-1 block text-xs font-semibold text-[#445B55]">Pengemudi</label>
            <select id="s-drv" bind:value={form.driver_id} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2.5 text-sm">
              <option value="">-- Alokasi nanti --</option>
              {#each drivers as d}
                <option value={String(d.id)}>{d.name} ({d.code})</option>
              {/each}
            </select>
          </div>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label for="s-price" class="mb-1 block text-xs font-semibold text-[#445B55]">Harga Kursi (IDR)</label>
            <input id="s-price" type="number" bind:value={form.price} min="1000" required class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2.5 text-sm" />
          </div>
          <div>
            <label for="s-status" class="mb-1 block text-xs font-semibold text-[#445B55]">Status</label>
            <select id="s-status" bind:value={form.status} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2.5 text-sm">
              <option value="scheduled">Terjadwal</option>
              <option value="boarding">Boarding</option>
              <option value="departed">Berangkat</option>
              <option value="arrived">Tiba</option>
              <option value="cancelled">Dibatalkan</option>
            </select>
          </div>
        </div>

        {#if formError}
          <p class="text-xs text-rose-600 font-medium">{formError}</p>
        {/if}

        <div class="flex justify-between items-center pt-3 border-t border-[#EFECE5]">
          {#if editingId}
            <button
              type="button"
              onclick={() => deleteSchedule(editingId!)}
              class="inline-flex items-center gap-1 rounded-xl border border-rose-200 px-3 py-2 text-xs font-semibold text-rose-700 cursor-pointer"
            >
              <Trash2 class="w-3.5 h-3.5" /> Hapus
            </button>
          {:else}
            <span></span>
          {/if}
          <div class="flex gap-2">
            <button type="button" onclick={() => (showModal = false)} class="rounded-xl border border-[#DFDBD2] px-4 py-2 text-xs font-semibold cursor-pointer">
              Batal
            </button>
            <button type="submit" disabled={saving} class="rounded-xl bg-[#D96B27] text-white px-5 py-2 text-xs font-bold cursor-pointer">
              {saving ? 'Menyimpan…' : 'Simpan Jadwal'}
            </button>
          </div>
        </div>
      </form>
    </div>
  </div>
{/if}

<!-- Batch Generate Modal -->
{#if showBatchModal}
  <div class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
    <div class="w-full max-w-lg rounded-2xl border border-[#DFDBD2] bg-white p-6 shadow-2xl space-y-4">
      <h2 class="text-xl font-bold text-[#0F2A24]">Generate Jadwal Otomatis</h2>
      <p class="text-xs text-[#445B55]">
        Buat jadwal keberangkatan berulang sekaligus untuk beberapa hari ke depan.
      </p>
      <form onsubmit={runBatchGenerate} class="space-y-3">
        <div>
          <label for="b-route" class="mb-1 block text-xs font-semibold text-[#445B55]">Rute</label>
          <select id="b-route" bind:value={batchForm.route_id} class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2.5 text-sm" required>
            {#each routes as rt}
              <option value={String(rt.id)}>
                {rt.origin_city} &rarr; {rt.destination_city} ({rt.fleet_class_name})
              </option>
            {/each}
          </select>
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label for="b-start" class="mb-1 block text-xs font-semibold text-[#445B55]">Mulai Tanggal</label>
            <input id="b-start" type="date" bind:value={batchForm.start_date} required class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2.5 text-sm" />
          </div>
          <div>
            <label for="b-days" class="mb-1 block text-xs font-semibold text-[#445B55]">Jumlah Hari (1–31)</label>
            <input id="b-days" type="number" min="1" max="31" bind:value={batchForm.days} required class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2.5 text-sm" />
          </div>
        </div>
        <div>
          <label for="b-times" class="mb-1 block text-xs font-semibold text-[#445B55]">Jam Berangkat (pisahkan koma)</label>
          <input id="b-times" type="text" bind:value={batchForm.times_text} required class="w-full rounded-xl border border-[#DFDBD2] px-3 py-2.5 font-mono text-sm" />
        </div>
        {#if batchError}
          <p class="text-xs text-rose-600">{batchError}</p>
        {/if}
        <div class="flex justify-end gap-2 pt-3 border-t border-[#EFECE5]">
          <button type="button" onclick={() => (showBatchModal = false)} class="rounded-xl border border-[#DFDBD2] px-4 py-2 text-xs font-semibold cursor-pointer">
            Batal
          </button>
          <button type="submit" disabled={generating} class="rounded-xl bg-[#D96B27] text-white px-5 py-2 text-xs font-bold cursor-pointer">
            {generating ? 'Membuat…' : 'Generate Sekarang'}
          </button>
        </div>
      </form>
    </div>
  </div>
{/if}

<PdfPreviewModal url={pdfUrl} title="Manifest Keberangkatan" onClose={() => (pdfUrl = '')} />
