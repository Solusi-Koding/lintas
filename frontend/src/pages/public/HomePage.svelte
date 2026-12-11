<script lang="ts">
  import { onMount } from 'svelte';
  import {
    Search,
    Ticket,
    QrCode,
    ArrowRight,
    ArrowUpDown,
    ChevronLeft,
    ChevronRight,
    Clock,
    Armchair,
    MapPin,
    Phone,
    Sparkles,
    Crown,
    Bus,
    Wifi,
    Zap,
    Coffee,
    CheckCircle2,
  } from '@lucide/svelte';
  import {
    api,
    type CompanySetting,
    type FleetClass,
    type Pool,
    type RouteItem,
    type Schedule,
  } from '../../lib/api';
  import { formatDateID, formatDuration, formatIDR, todayISO } from '../../lib/format';
  import { navigate } from '../../lib/router.svelte';
  import JavaCorridorVisual from '../../components/JavaCorridorVisual.svelte';
  import BoardingFlowVisual from '../../components/BoardingFlowVisual.svelte';
  import SeatMap from '../../components/SeatMap.svelte';

  import heroShuttleImg from '../../assets/photos/hero-shuttle.jpg';
  import cabinCaptainImg from '../../assets/photos/cabin-captain.jpg';
  import loungePoolImg from '../../assets/photos/lounge-pool.jpg';
  import highwayDawnImg from '../../assets/photos/highway-dawn.jpg';

  let { onCompanyLoaded }: { onCompanyLoaded?: (c: CompanySetting) => void } = $props();

  let company = $state<CompanySetting | null>(null);
  let pools = $state<Pool[]>([]);
  let fleetClasses = $state<FleetClass[]>([]);
  let routes = $state<RouteItem[]>([]);
  let todaySchedules = $state<Schedule[]>([]);
  let sampleCodes = $state<{ code: string; status: string }[]>([]);
  let loading = $state(true);

  let consoleTab = $state<'book' | 'ticket'>('book');
  let originPoolId = $state('');
  let destinationPoolId = $state('');
  let departureDate = $state(todayISO());
  let passengers = $state('1');
  let searchError = $state('');
  let ticketCodeInput = $state('');
  let scheduleCorridor = $state<'all' | 'jkt-bdg' | 'bdg-yog' | 'smg-sby'>('all');
  let activeClassCode = $state('PREM');

  const todayTag = todayISO().replaceAll('-', '');

  const classSpecs: Record<string, { badge: string; headline: string; perks: string[]; tone: string }> = {
    PREM: {
      badge: 'Suite Privat 1-1',
      headline: 'Sandaran rebah hingga 150°, legrest panjang, dan akses Lounge VIP.',
      perks: ['Legrest 150°', 'Bantal & Selimut', 'USB-C Fast', 'Lounge VIP'],
      tone: 'bg-[#F5EFE3] text-[#8E5B15] border-[#E6D5B8]',
    },
    EXEC: {
      badge: 'Favorit Bisnis 2-1',
      headline: 'Captain seat kulit ergonomis dengan ruang kaki lapang untuk perjalanan dinas.',
      perks: ['Captain Seat', 'USB-C Kabin', 'Wi-Fi', 'Snack Hangat'],
      tone: 'bg-[#ECF2EE] text-[#0C2922] border-[#C9DBD0]',
    },
    REG: {
      badge: 'Komuter Hemat 2-2',
      headline: 'Kabin sejuk terawat dengan tarif ekonomis dan keberangkatan tepat waktu.',
      perks: ['AC Kabin Penuh', 'Port USB', 'Bagasi 15kg', 'Air Mineral'],
      tone: 'bg-stone-100 text-stone-700 border-stone-200',
    },
  };

  const filteredSchedules = $derived.by(() => {
    const list = todaySchedules.filter((s) => {
      if (scheduleCorridor === 'all') return true;
      const pair = `${s.origin_city} ${s.destination_city}`.toLowerCase();
      if (scheduleCorridor === 'jkt-bdg') return (pair.includes('jakarta') || pair.includes('bekasi')) && pair.includes('bandung');
      if (scheduleCorridor === 'bdg-yog') return pair.includes('bandung') && pair.includes('yogyakarta');
      if (scheduleCorridor === 'smg-sby') return pair.includes('semarang') || pair.includes('surabaya');
      return true;
    });
    return list.slice(0, 6);
  });

  const selectedFleetClass = $derived(
    fleetClasses.find((fc) => fc.code === activeClassCode) || fleetClasses[0] || null
  );

  onMount(async () => {
    try {
      const data = await api.get<{
        company: CompanySetting;
        pools: Pool[];
        fleet_classes: FleetClass[];
        routes: RouteItem[];
        today_schedules: Schedule[];
        sample_codes?: { code: string; status: string }[];
      }>('/api/public/profile');
      company = data.company;
      pools = data.pools || [];
      fleetClasses = data.fleet_classes || [];
      routes = data.routes || [];
      todaySchedules = data.today_schedules || [];
      sampleCodes = data.sample_codes || [];
      if (data.company && onCompanyLoaded) onCompanyLoaded(data.company);
      if (fleetClasses.length > 0 && !fleetClasses.some((f) => f.code === activeClassCode)) {
        activeClassCode = fleetClasses[0].code;
      }
      if (pools.length >= 2) {
        const jkt = pools.find((p) => p.code.startsWith('JKT')) || pools[0];
        const bdg = pools.find((p) => p.code.startsWith('BDG')) || pools[1];
        originPoolId = String(jkt.id);
        destinationPoolId = String(bdg.id);
      }
    } finally {
      loading = false;
    }
  });

  function swapPools() {
    searchError = '';
    const tmp = originPoolId;
    originPoolId = destinationPoolId;
    destinationPoolId = tmp;
  }

  function handleSearch(e: Event) {
    e.preventDefault();
    searchError = '';
    if (originPoolId && destinationPoolId && originPoolId === destinationPoolId) {
      searchError = 'Pool asal dan tujuan harus berbeda.';
      return;
    }
    const qs = new URLSearchParams();
    if (originPoolId) qs.set('origin_pool_id', originPoolId);
    if (destinationPoolId) qs.set('destination_pool_id', destinationPoolId);
    if (departureDate) qs.set('date', departureDate);
    if (passengers) qs.set('passengers', passengers);
    navigate(`/pesan?${qs.toString()}`);
  }

  function handleTicketLookup(e: Event) {
    e.preventDefault();
    const cleaned = ticketCodeInput.trim().toUpperCase();
    navigate(cleaned ? `/cek-tiket/${encodeURIComponent(cleaned)}` : '/cek-tiket');
  }

  function pickSchedule(s: Schedule) {
    navigate(
      `/pesan?schedule_id=${s.id}&date=${s.departure_date}&origin_pool_id=${s.origin_pool_id}&destination_pool_id=${s.destination_pool_id}`
    );
  }
</script>

<!-- Section 1: Focused Split Hero with Direct Search / Check-Ticket Widget -->
<section class="bg-[#FAF8F4] pt-5 pb-12 sm:pt-7 sm:pb-14">
  <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
    <div class="relative rounded-3xl overflow-hidden bg-[#0C2922] shadow-xl border border-[#184237]">
      <img
        src={heroShuttleImg}
        alt="Armada shuttle eksekutif Lintas"
        class="absolute inset-0 w-full h-full object-cover object-center opacity-45"
      />
      <div class="absolute inset-0 bg-gradient-to-r from-[#0C2922]/96 via-[#0C2922]/85 to-[#0C2922]/60"></div>

      <div class="relative z-10 grid lg:grid-cols-12 gap-6 lg:gap-8 items-center p-5 sm:p-10 lg:p-12">
        <!-- Left Copy & Popular Corridors -->
        <div class="lg:col-span-6 space-y-4 sm:space-y-5 animate-fade-up">
          <div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-white/10 backdrop-blur-md border border-white/15 text-[11px] font-semibold text-[#E5A93C]">
            <span class="w-1.5 h-1.5 rounded-full bg-emerald-400"></span>
            <span>Shuttle Eksekutif Jawa &bull; {pools.length || 6} Pool Resmi</span>
          </div>

          <h1 class="text-2xl sm:text-5xl font-bold tracking-[-0.03em] leading-[1.08] text-white">
            Perjalanan Antar-Kota yang Tenang, Rapi &amp; Pasti.
          </h1>

          <p class="text-xs sm:text-base text-emerald-50/85 max-w-xl leading-relaxed">
            Kunci nomor kursi langsung dari denah kabin live, selesaikan pembayaran, dan check-in mudah lewat QR e-ticket di pool.
          </p>

          <div class="hidden sm:flex flex-wrap gap-x-5 gap-y-2 pt-1 text-xs font-medium text-emerald-50/90">
            <span class="inline-flex items-center gap-1.5">
              <Armchair class="w-3.5 h-3.5 text-[#E5A93C]" /> Pilih Kursi Sendiri
            </span>
            <span class="inline-flex items-center gap-1.5">
              <Clock class="w-3.5 h-3.5 text-[#E5A93C]" /> Berangkat Tiap Jam
            </span>
            <span class="inline-flex items-center gap-1.5">
              <QrCode class="w-3.5 h-3.5 text-[#E5A93C]" /> QR Boarding Pass
            </span>
          </div>

          {#if routes.length > 0}
            <div class="hidden lg:block pt-2 space-y-2">
              <div class="text-[11px] font-mono uppercase tracking-wider text-emerald-100/60">Rute Populer Hari Ini</div>
              <div class="flex flex-wrap gap-2">
                {#each routes.slice(0, 3) as rt}
                  <button
                    type="button"
                    onclick={() =>
                      navigate(
                        `/pesan?origin_pool_id=${rt.origin_pool_id}&destination_pool_id=${rt.destination_pool_id}&date=${todayISO()}`
                      )}
                    class="px-3 py-1.5 rounded-full bg-white/10 hover:bg-[#E5A93C] hover:text-[#0C2922] border border-white/15 text-xs font-semibold text-white cursor-pointer transition-colors"
                  >
                    {rt.origin_city} &rarr; {rt.destination_city} &bull; {formatIDR(rt.base_price)}
                  </button>
                {/each}
              </div>
            </div>
          {/if}
        </div>

        <!-- Right: Unified Booking & Ticket Search Widget Above the Fold -->
        <div class="lg:col-span-6">
          <div class="bg-white rounded-3xl p-5 sm:p-6 shadow-2xl border border-white/20 text-[#0C2922] space-y-4">
            <div class="flex items-center justify-between gap-2">
              <div class="inline-flex rounded-full bg-[#FAF8F4] border border-[#E5DFD2] p-1">
                <button
                  type="button"
                  onclick={() => (consoleTab = 'book')}
                  class="py-1.5 px-4 rounded-full text-xs font-bold flex items-center gap-1.5 transition-all cursor-pointer {consoleTab === 'book'
                    ? 'bg-[#0C2922] text-white shadow-2xs'
                    : 'text-[#445B55] hover:text-[#0C2922]'}"
                >
                  <Ticket class="w-3.5 h-3.5 {consoleTab === 'book' ? 'text-[#E5A93C]' : 'text-[#445B55]/60'}" />
                  <span>Cari Jadwal</span>
                </button>

                <button
                  type="button"
                  onclick={() => (consoleTab = 'ticket')}
                  class="py-1.5 px-4 rounded-full text-xs font-bold flex items-center gap-1.5 transition-all cursor-pointer {consoleTab === 'ticket'
                    ? 'bg-[#0C2922] text-white shadow-2xs'
                    : 'text-[#445B55] hover:text-[#0C2922]'}"
                >
                  <QrCode class="w-3.5 h-3.5 {consoleTab === 'ticket' ? 'text-[#E5A93C]' : 'text-[#445B55]/60'}" />
                  <span>Cek E-Ticket</span>
                </button>
              </div>
              <span class="hidden sm:inline text-[11px] font-medium text-[#445B55]">Harga jujur tanpa biaya tersembunyi</span>
            </div>

            {#if consoleTab === 'book'}
              <form onsubmit={handleSearch} class="space-y-3">
                <div class="grid grid-cols-1 sm:grid-cols-12 gap-2.5 items-end">
                  <div class="sm:col-span-5">
                    <label class="block text-[11px] font-semibold text-[#445B55] mb-1" for="h_orig">Dari Pool</label>
                    <select
                      id="h_orig"
                      bind:value={originPoolId}
                      onchange={() => (searchError = '')}
                      class="w-full px-3.5 py-2.5 rounded-2xl bg-[#FAF8F4] border border-[#DFDBD2] text-sm font-semibold text-[#0C2922] focus:border-[#0C2922] focus:bg-white focus:outline-none"
                    >
                      <option value="">Semua Pool</option>
                      {#each pools as p}
                        <option value={String(p.id)}>{p.city} ({p.code})</option>
                      {/each}
                    </select>
                  </div>

                  <div class="sm:col-span-2 flex justify-center">
                    <button
                      type="button"
                      onclick={swapPools}
                      title="Tukar pool"
                      aria-label="Tukar pool"
                      class="w-10 h-10 rounded-full border border-[#DFDBD2] bg-[#FAF8F4] hover:bg-[#0C2922] hover:text-white flex items-center justify-center transition-colors cursor-pointer"
                    >
                      <ArrowUpDown class="w-4 h-4" />
                    </button>
                  </div>

                  <div class="sm:col-span-5">
                    <label class="block text-[11px] font-semibold text-[#445B55] mb-1" for="h_dest">Tujuan Pool</label>
                    <select
                      id="h_dest"
                      bind:value={destinationPoolId}
                      onchange={() => (searchError = '')}
                      class="w-full px-3.5 py-2.5 rounded-2xl bg-[#FAF8F4] border border-[#DFDBD2] text-sm font-semibold text-[#0C2922] focus:border-[#0C2922] focus:bg-white focus:outline-none"
                    >
                      <option value="">Semua Pool</option>
                      {#each pools as p}
                        <option value={String(p.id)}>{p.city} ({p.code})</option>
                      {/each}
                    </select>
                  </div>
                </div>

                <div class="grid grid-cols-2 gap-2.5">
                  <div>
                    <label class="block text-[11px] font-semibold text-[#445B55] mb-1" for="h_date">Tanggal Berangkat</label>
                    <input
                      id="h_date"
                      type="date"
                      bind:value={departureDate}
                      class="w-full px-3.5 py-2.5 rounded-2xl bg-[#FAF8F4] border border-[#DFDBD2] text-sm font-semibold text-[#0C2922] focus:border-[#0C2922] focus:bg-white focus:outline-none"
                    />
                  </div>
                  <div>
                    <label class="block text-[11px] font-semibold text-[#445B55] mb-1" for="h_pax">Jumlah Kursi</label>
                    <select
                      id="h_pax"
                      bind:value={passengers}
                      class="w-full px-3.5 py-2.5 rounded-2xl bg-[#FAF8F4] border border-[#DFDBD2] text-sm font-semibold text-[#0C2922] focus:border-[#0C2922] focus:bg-white focus:outline-none"
                    >
                      <option value="1">1 Penumpang</option>
                      <option value="2">2 Penumpang</option>
                      <option value="3">3 Penumpang</option>
                      <option value="4">4 Penumpang</option>
                    </select>
                  </div>
                </div>

                {#if searchError}
                  <div class="rounded-xl bg-rose-50 border border-rose-200 px-3 py-2 text-xs font-semibold text-rose-700">
                    {searchError}
                  </div>
                {/if}

                <button
                  type="submit"
                  class="w-full py-3.5 px-5 rounded-full bg-[#C8832B] hover:bg-[#A6691B] text-white font-bold text-sm cursor-pointer transition-colors flex items-center justify-center gap-2 shadow-xs"
                >
                  <Search class="w-4 h-4" />
                  <span>Cari Jadwal &amp; Pilih Kursi</span>
                </button>
              </form>
            {:else}
              <form onsubmit={handleTicketLookup} class="space-y-3.5">
                <div>
                  <label class="block text-[11px] font-semibold text-[#445B55] mb-1" for="h_ticket">Kode Booking / QR Tiket</label>
                  <div class="relative">
                    <Search class="w-4 h-4 text-[#445B55] absolute left-3.5 top-1/2 -translate-y-1/2" />
                    <input
                      id="h_ticket"
                      type="text"
                      bind:value={ticketCodeInput}
                      placeholder={`Contoh: ${sampleCodes[0]?.code || `LNT-${todayTag}-0001`}`}
                      class="w-full pl-10 pr-4 py-3 rounded-2xl bg-[#FAF8F4] border border-[#DFDBD2] text-sm font-mono font-semibold uppercase focus:border-[#0C2922] focus:bg-white focus:outline-none"
                    />
                  </div>
                </div>

                {#if sampleCodes.length > 0}
                  <div class="flex flex-wrap items-center gap-1.5 text-[11px] text-[#445B55]">
                    <span>Contoh:</span>
                    {#each sampleCodes.slice(0, 2) as demo}
                      <button
                        type="button"
                        onclick={() => navigate(`/cek-tiket/${encodeURIComponent(demo.code)}`)}
                        class="px-2.5 py-1 rounded-full bg-[#FAF8F4] hover:bg-[#ECF2EE] border border-[#E5DFD2] font-mono font-semibold text-[#0C2922] cursor-pointer transition-colors"
                      >
                        {demo.code}
                      </button>
                    {/each}
                  </div>
                {/if}

                <button
                  type="submit"
                  class="w-full py-3.5 px-5 rounded-full bg-[#C8832B] hover:bg-[#A6691B] text-white font-bold text-sm flex items-center justify-center gap-2 cursor-pointer shadow-xs"
                >
                  <span>Buka E-Ticket &amp; Status Bayar</span>
                  <ArrowRight class="w-4 h-4" />
                </button>
              </form>
            {/if}
          </div>
        </div>
      </div>
    </div>
  </div>
</section>

<!-- Section 2: Perforated Boarding Ticket Departures (No Hero Duplication) -->
<section class="py-12 lg:py-16 bg-white border-t border-[#E5DFD2]">
  <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
    <div class="flex flex-wrap items-end justify-between gap-4 mb-6">
      <div>
        <span class="text-xs font-semibold text-[#C8832B]">
          Jadwal Hari Ini &bull; {formatDateID(todayISO())}
        </span>
        <h2 class="text-2xl sm:text-3xl font-bold text-[#0C2922] tracking-[-0.025em] mt-1">
          Keberangkatan Tersedia Sekarang
        </h2>
      </div>
      <a
        href="/pesan"
        onclick={(e) => { e.preventDefault(); navigate('/pesan'); }}
        class="inline-flex items-center gap-1.5 px-4 py-2 rounded-full bg-[#FAF8F4] border border-[#E5DFD2] text-xs font-bold text-[#0C2922] hover:bg-[#0C2922] hover:text-white transition-colors"
      >
        Lihat Semua Jadwal <ArrowRight class="w-3.5 h-3.5" />
      </a>
    </div>

    <div class="flex items-center gap-2 overflow-x-auto no-scrollbar pb-5">
      {#each [
        { k: 'all', l: 'Semua Koridor' },
        { k: 'jkt-bdg', l: 'Jakarta ↔ Bandung' },
        { k: 'bdg-yog', l: 'Bandung ↔ Yogyakarta' },
        { k: 'smg-sby', l: 'Semarang & Surabaya' },
      ] as tab}
        <button
          type="button"
          onclick={() => (scheduleCorridor = tab.k as typeof scheduleCorridor)}
          class="px-3.5 py-1.5 rounded-full text-xs font-semibold border whitespace-nowrap transition-colors cursor-pointer {scheduleCorridor === tab.k
            ? 'bg-[#0C2922] border-[#0C2922] text-white'
            : 'bg-[#FAF8F4] border-[#E5DFD2] text-[#445B55] hover:border-[#0C2922]'}"
        >
          {tab.l}
        </button>
      {/each}
    </div>

    {#if loading}
      <div class="rounded-2xl border border-[#E5DFD2] bg-[#FAF8F4] p-8 text-sm text-[#445B55]">Memuat jadwal…</div>
    {:else if filteredSchedules.length === 0}
      <div class="rounded-2xl border border-[#E5DFD2] bg-[#FAF8F4] p-8 text-sm text-[#445B55] flex flex-wrap items-center justify-between gap-4">
        <span>Tidak ada jadwal tersisa untuk filter koridor ini hari ini.</span>
        <button
          type="button"
          onclick={() => navigate('/pesan')}
          class="px-4 py-2 rounded-full bg-[#0C2922] text-white text-xs font-bold cursor-pointer"
        >
          Cek Jadwal Besok
        </button>
      </div>
    {:else}
      <div class="grid md:grid-cols-2 lg:grid-cols-3 gap-5">
        {#each filteredSchedules as s}
          <div class="relative rounded-2xl border border-[#E5DFD2] bg-[#FAF8F4]/55 hover:bg-white hover:border-[#0C2922]/35 transition-all shadow-2xs flex flex-col justify-between overflow-hidden">
            <div class="p-5 pb-4 space-y-4">
              <div class="flex items-center justify-between gap-2">
                <span class="px-2.5 py-1 rounded-full bg-[#ECF2EE] text-[#0C2922] text-[11px] font-bold">
                  {s.fleet_class_name}
                </span>
                <span class="font-mono text-[11px] font-semibold text-[#445B55]">
                  Sisa {s.available_seats} kursi
                </span>
              </div>

              <div class="flex items-center justify-between gap-2">
                <div>
                  <div class="font-mono text-2xl font-extrabold text-[#0C2922] leading-none tabular-nums">{s.departure_time}</div>
                  <div class="text-xs font-bold text-[#0C2922] mt-1">{s.origin_city}</div>
                </div>

                <div class="flex-1 flex flex-col items-center px-2">
                  <span class="text-[10px] font-mono text-[#445B55]">{formatDuration(s.duration_minutes)}</span>
                  <div class="w-full border-t border-dashed border-[#DFDBD2] my-1.5 relative flex justify-center">
                    <span class="w-1.5 h-1.5 rounded-full bg-[#C8832B] -mt-[4px]"></span>
                  </div>
                </div>

                <div class="text-right">
                  <div class="font-mono text-lg font-bold text-[#445B55] leading-none tabular-nums">{s.arrival_time}</div>
                  <div class="text-xs font-semibold text-[#445B55] mt-1">{s.destination_city}</div>
                </div>
              </div>
            </div>

            <div class="relative flex items-center px-5">
              <span class="w-4 h-4 rounded-full bg-white border-r border-[#E5DFD2] -ml-7 shrink-0"></span>
              <div class="flex-1 border-t border-dashed border-[#DFDBD2]"></div>
              <span class="w-4 h-4 rounded-full bg-white border-l border-[#E5DFD2] -mr-7 shrink-0"></span>
            </div>

            <div class="p-5 pt-3.5 flex items-center justify-between gap-3">
              <div>
                <div class="text-[10px] text-[#445B55]">Tarif per kursi</div>
                <div class="text-lg font-extrabold text-[#0C2922] tabular-nums">{formatIDR(s.price)}</div>
              </div>
              <button
                type="button"
                onclick={() => pickSchedule(s)}
                class="px-4 py-2 rounded-full bg-[#0C2922] hover:bg-[#C8832B] text-white text-xs font-bold inline-flex items-center gap-1.5 transition-colors cursor-pointer"
              >
                <span>Pilih Kursi</span>
                <ArrowRight class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>
        {/each}

        {#if filteredSchedules.length % 3 !== 0}
          <button
            type="button"
            onclick={() => navigate('/pesan')}
            class="rounded-2xl border border-dashed border-[#C9C2B3] bg-[#FAF8F4]/70 hover:bg-[#ECF2EE]/50 hover:border-[#0C2922] p-6 flex flex-col items-center justify-center text-center gap-2.5 transition-all cursor-pointer min-h-[190px]"
          >
            <div class="w-10 h-10 rounded-full bg-[#0C2922] text-[#E5A93C] flex items-center justify-center">
              <Clock class="w-4 h-4" />
            </div>
            <div class="font-bold text-sm text-[#0C2922]">Cari Jadwal Besok &amp; Rute Lain</div>
            <p class="text-xs text-[#445B55] max-w-[220px]">Lihat seluruh keberangkatan pagi, siang, hingga malam antar-kota Jawa.</p>
          </button>
        {/if}
      </div>
    {/if}
  </div>
</section>

<!-- Section 3: Interactive Tabbed Cabin Showcase -->
<section class="py-16 lg:py-18 bg-[#FAF8F4] border-y border-[#E5DFD2]">
  <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
    <div class="mb-8 flex flex-wrap items-end justify-between gap-4">
      <div>
        <span class="text-xs font-semibold text-[#C8832B]">Pilihan Kelas Kabin</span>
        <h2 class="text-2xl sm:text-3xl font-bold text-[#0C2922] tracking-[-0.025em] mt-1">
          Bandingkan Denah Kursi Sebelum Memesan
        </h2>
      </div>
      <span class="text-xs text-[#445B55]">Klik salah satu kelas untuk melihat susunan kursinya</span>
    </div>

    <div class="grid lg:grid-cols-12 gap-6 items-stretch">
      <div class="lg:col-span-5 flex flex-col gap-3">
        {#each fleetClasses as fc}
          {@const active = fc.code === (selectedFleetClass?.code || activeClassCode)}
          {@const spec = classSpecs[fc.code] || classSpecs.EXEC}
          <button
            type="button"
            onclick={() => (activeClassCode = fc.code)}
            class="text-left rounded-2xl p-5 border transition-all cursor-pointer flex flex-col gap-2 {active
              ? 'bg-white border-[#0C2922] shadow-md ring-1 ring-[#0C2922]/15'
              : 'bg-white/60 border-[#E5DFD2] hover:bg-white'}"
          >
            <div class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-2.5">
                <div
                  class="w-9 h-9 rounded-full flex items-center justify-center {active
                    ? 'bg-[#0C2922] text-[#E5A93C]'
                    : 'bg-[#FAF8F4] text-[#445B55] border border-[#E5DFD2]'}"
                >
                  {#if fc.code === 'PREM'}
                    <Crown class="w-4 h-4" />
                  {:else if fc.code === 'EXEC'}
                    <Sparkles class="w-4 h-4" />
                  {:else}
                    <Bus class="w-4 h-4" />
                  {/if}
                </div>
                <div>
                  <div class="font-bold text-base text-[#0C2922]">{fc.name}</div>
                  <div class="text-[11px] font-mono text-[#445B55]">{fc.seat_capacity} Kursi Kabin</div>
                </div>
              </div>
              <span class="px-2.5 py-0.5 rounded-full text-[11px] font-semibold border {spec.tone}">
                {spec.badge}
              </span>
            </div>
            <p class="text-xs text-[#445B55] leading-relaxed pl-11.5">
              {spec.headline}
            </p>
          </button>
        {/each}
      </div>

      <div class="lg:col-span-7 bg-white rounded-3xl border border-[#E5DFD2] p-6 sm:p-8 shadow-2xs flex flex-col justify-between gap-6">
        {#if selectedFleetClass}
          {@const spec = classSpecs[selectedFleetClass.code] || classSpecs.EXEC}
          <div class="flex flex-wrap items-center justify-between gap-3 border-b border-[#EFECE5] pb-4">
            <div>
              <span class="text-[11px] font-mono font-semibold text-[#C8832B]">{selectedFleetClass.code} CABIN LAYOUT</span>
              <h3 class="text-xl font-bold text-[#0C2922]">{selectedFleetClass.name} ({selectedFleetClass.seat_capacity} Seat)</h3>
            </div>
            <button
              type="button"
              onclick={() => navigate(`/pesan?fleet_class_id=${selectedFleetClass.id}&date=${todayISO()}`)}
              class="px-5 py-2.5 rounded-full bg-[#0C2922] hover:bg-[#C8832B] text-white text-xs font-bold inline-flex items-center gap-1.5 transition-colors cursor-pointer"
            >
              <span>Jadwal {selectedFleetClass.name}</span>
              <ArrowRight class="w-3.5 h-3.5" />
            </button>
          </div>

          <div class="grid sm:grid-cols-12 gap-6 items-center">
            <div class="sm:col-span-6">
              <SeatMap seatLayoutJson={selectedFleetClass.seat_layout} compact={true} />
            </div>
            <div class="sm:col-span-6 space-y-3">
              <div class="text-xs font-semibold text-[#445B55]">Fasilitas Termasuk Tiket:</div>
              <div class="grid grid-cols-1 gap-2">
                {#each spec.perks as perk}
                  <div class="flex items-center gap-2.5 px-3.5 py-2.5 rounded-xl bg-[#FAF8F4] border border-[#EFECE5] text-xs font-semibold text-[#0C2922]">
                    <CheckCircle2 class="w-4 h-4 text-emerald-600 shrink-0" />
                    <span>{perk}</span>
                  </div>
                {/each}
              </div>
            </div>
          </div>
        {/if}
      </div>
    </div>
  </div>
</section>

<!-- Section 4: 4 Langkah Simpel (At-a-Glance, No Confusing Click Tabs) -->
<section class="bg-white py-14 lg:py-16 border-b border-[#E5DFD2]">
  <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
    <BoardingFlowVisual />
  </div>
</section>

<!-- Section 5: Interactive Trans-Java Corridor Map -->
<section class="bg-[#0A201B] bg-forest-grid py-16 lg:py-20 border-b border-white/10">
  <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
    <JavaCorridorVisual {pools} />
  </div>
</section>

<!-- Section 6: Asymmetric Bento Hospitality Gallery -->
<section class="bg-white py-16 lg:py-18">
  <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
    <div class="flex flex-wrap items-end justify-between gap-4 mb-8">
      <div>
        <span class="text-xs font-semibold text-[#C8832B]">Pengalaman Kabin &amp; Lounge</span>
        <h2 class="text-2xl sm:text-3xl font-bold text-[#0C2922] tracking-[-0.025em] mt-1">
          Nyaman Sejak Tiba di Pool
        </h2>
      </div>
      <div class="flex items-center gap-4 text-xs font-semibold text-[#445B55]">
        <span class="inline-flex items-center gap-1.5"><Wifi class="w-4 h-4 text-[#C8832B]" /> Wi-Fi</span>
        <span class="inline-flex items-center gap-1.5"><Zap class="w-4 h-4 text-[#C8832B]" /> USB-C</span>
        <span class="inline-flex items-center gap-1.5"><Coffee class="w-4 h-4 text-[#C8832B]" /> Lounge</span>
      </div>
    </div>

    <div class="grid md:grid-cols-12 gap-5">
      <div class="md:col-span-6 relative rounded-3xl overflow-hidden h-80 md:h-[420px] group border border-[#E5DFD2]">
        <img
          src={cabinCaptainImg}
          alt="Kursi captain seat kulit di kabin shuttle"
          class="w-full h-full object-cover group-hover:scale-[1.03] transition-transform duration-700"
        />
        <div class="absolute inset-0 bg-gradient-to-t from-[#0C2922]/90 via-[#0C2922]/15 to-transparent"></div>
        <div class="absolute bottom-6 left-6 right-6 text-white space-y-1.5">
          <span class="inline-block px-3 py-1 rounded-full bg-white/90 text-[#0C2922] text-[11px] font-bold">
            Kabin Captain Seat
          </span>
          <h3 class="font-bold text-xl">Sandaran Rebah &amp; Ruang Kaki Lega</h3>
        </div>
      </div>

      <div class="md:col-span-6 grid grid-rows-2 gap-5 h-auto md:h-[420px]">
        <div class="relative rounded-3xl overflow-hidden h-52 md:h-full group border border-[#E5DFD2]">
          <img
            src={loungePoolImg}
            alt="Ruang tunggu lounge keberangkatan"
            class="w-full h-full object-cover group-hover:scale-[1.03] transition-transform duration-700"
          />
          <div class="absolute inset-0 bg-gradient-to-t from-[#0C2922]/90 via-[#0C2922]/20 to-transparent"></div>
          <div class="absolute bottom-5 left-5 right-5 text-white flex items-end justify-between gap-3">
            <div>
              <span class="inline-block px-2.5 py-0.5 rounded-full bg-white/90 text-[#0C2922] text-[10px] font-bold mb-1">
                Lounge Keberangkatan
              </span>
              <h3 class="font-bold text-lg">Ruang Tunggu Sejuk &amp; Check-In Cepat</h3>
            </div>
          </div>
        </div>

        <div class="relative rounded-3xl overflow-hidden h-52 md:h-full group border border-[#E5DFD2]">
          <img
            src={highwayDawnImg}
            alt="Tol Trans-Jawa di pagi hari"
            class="w-full h-full object-cover group-hover:scale-[1.03] transition-transform duration-700"
          />
          <div class="absolute inset-0 bg-gradient-to-t from-[#0C2922]/90 via-[#0C2922]/20 to-transparent"></div>
          <div class="absolute bottom-5 left-5 right-5 text-white flex items-end justify-between gap-3">
            <div>
              <span class="inline-block px-2.5 py-0.5 rounded-full bg-white/90 text-[#0C2922] text-[10px] font-bold mb-1">
                Tol Trans-Jawa
              </span>
              <h3 class="font-bold text-lg">Rute Langsung Bebas Hambatan</h3>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</section>

<!-- Section 7: Closing CTA (Pool details live in Corridor Visual above without duplication) -->
<section class="border-t border-[#E5DFD2] bg-[#FAF8F4] py-12 lg:py-16">
  <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
    <div class="rounded-3xl bg-[#ECF2EE] border border-[#C9DBD0] p-7 sm:p-10 flex flex-col md:flex-row items-start md:items-center justify-between gap-6">
      <div class="space-y-1.5">
        <span class="text-xs font-semibold text-[#C8832B]">Siap Berangkat?</span>
        <h3 class="text-2xl sm:text-3xl font-bold text-[#0C2922] tracking-tight max-w-lg">
          Kunci Kursi Pilihan Anda dalam Hitungan Detik.
        </h3>
      </div>
      <div class="flex flex-wrap gap-3 shrink-0">
        <button
          type="button"
          onclick={() => navigate('/pesan')}
          class="px-6 py-3.5 rounded-full bg-[#0C2922] hover:bg-[#143D33] text-white font-bold text-sm inline-flex items-center gap-2 cursor-pointer transition-colors"
        >
          <Ticket class="w-4 h-4 text-[#E5A93C]" /> Pesan Tiket
        </button>
        <button
          type="button"
          onclick={() => navigate('/cek-tiket')}
          class="px-6 py-3.5 rounded-full bg-white hover:bg-[#F3EFE6] border border-[#DFDBD2] text-[#0C2922] font-semibold text-sm inline-flex items-center gap-2 cursor-pointer transition-colors"
        >
          <QrCode class="w-4 h-4 text-[#C8832B]" /> Cek E-Ticket
        </button>
      </div>
    </div>
  </div>
</section>
