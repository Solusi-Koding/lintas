<script lang="ts">
  import { onMount } from 'svelte';
  import {
    Search,
    ArrowUpDown,
    ArrowRight,
    Clock,
    Armchair,
    Bus,
    QrCode,
    Landmark,
    Wallet,
    CheckCircle2,
    Printer,
    Copy,
    Check,
    User,
    X,
  } from '@lucide/svelte';
  import {
    api,
    type Booking,
    type BookingSeat,
    type CompanySetting,
    type FleetClass,
    type Pool,
    type Schedule,
  } from '../../lib/api';
  import { formatDateID, formatDuration, formatIDR, todayISO } from '../../lib/format';
  import { navigate, router } from '../../lib/router.svelte';
  import SeatMap from '../../components/SeatMap.svelte';
  import TicketQrSvg from '../../components/TicketQrSvg.svelte';
  import BarcodeSvg from '../../components/BarcodeSvg.svelte';
  import cabinCaptainImg from '../../assets/photos/cabin-captain.jpg';

  let { company = null }: { company?: CompanySetting | null } = $props();

  let pools = $state<Pool[]>([]);
  let fleetClasses = $state<FleetClass[]>([]);
  let schedules = $state<Schedule[]>([]);
  let loading = $state(false);
  let errorMsg = $state('');

  let originPoolId = $state('');
  let destinationPoolId = $state('');
  let departureDate = $state(todayISO());
  let fleetClassId = $state('');
  let passengersFilter = $state('1');
  let sortBy = $state<'earliest' | 'cheapest'>('earliest');

  // Selected schedule & seat map state
  let activeSchedule = $state<Schedule | null>(null);
  let occupiedSeats = $state<string[]>([]);
  let loadingSeats = $state(false);
  let selectedSeats = $state<string[]>([]);
  let seatPassengers = $state<Record<string, { name: string; phone: string }>>({});

  // Checkout form
  let passengerName = $state('');
  let passengerPhone = $state('');
  let passengerEmail = $state('');
  let pickupNotes = $state('');
  let paymentMethod = $state<'qris' | 'transfer' | 'cash'>('qris');
  let submitting = $state(false);
  let submitError = $state('');

  // Reservation & payment proof state
  let createdBooking = $state<Booking | null>(null);
  let createdSeats = $state<BookingSeat[]>([]);
  let copiedCode = $state(false);
  let proofSenderName = $state('');
  let proofReferenceNo = $state('');
  let confirmingProof = $state(false);
  let proofError = $state('');
  let proofSuccess = $state('');
  let refreshingTicket = $state(false);

  const quickDates = $derived.by(() => {
    const base = new Date();
    return [0, 1, 2].map((offset) => {
      const d = new Date(base);
      d.setDate(base.getDate() + offset);
      const y = d.getFullYear();
      const m = String(d.getMonth() + 1).padStart(2, '0');
      const day = String(d.getDate()).padStart(2, '0');
      const iso = `${y}-${m}-${day}`;
      const label = offset === 0 ? 'Hari Ini' : offset === 1 ? 'Besok' : 'Lusa';
      return { iso, label, sub: formatDateID(iso) };
    });
  });

  const sortedSchedules = $derived.by(() => {
    const list = [...schedules];
    if (sortBy === 'cheapest') {
      list.sort((a, b) => a.price - b.price || a.departure_time.localeCompare(b.departure_time));
    } else {
      list.sort((a, b) => a.departure_time.localeCompare(b.departure_time));
    }
    return list;
  });

  const currentStep = $derived.by(() => {
    if (createdBooking) return 4;
    if (activeSchedule && selectedSeats.length > 0) return 3;
    if (activeSchedule) return 2;
    return 1;
  });

  onMount(async () => {
    const qs = new URLSearchParams(router.search);
    originPoolId = qs.get('origin_pool_id') || '';
    destinationPoolId = qs.get('destination_pool_id') || '';
    departureDate = qs.get('date') || todayISO();
    fleetClassId = qs.get('fleet_class_id') || '';
    passengersFilter = qs.get('passengers') || '1';
    const preselectId = qs.get('schedule_id');

    try {
      const prof = await api.get<{ pools: Pool[]; fleet_classes: FleetClass[] }>('/api/public/profile');
      pools = prof.pools || [];
      fleetClasses = prof.fleet_classes || [];
    } catch {
      // ignore
    }

    await searchSchedules();

    if (preselectId) {
      const target = schedules.find((s) => String(s.id) === preselectId);
      if (target) {
        await selectSchedule(target);
      } else {
        await loadScheduleById(Number(preselectId));
      }
    }
  });

  async function searchSchedules(e?: Event) {
    if (e) e.preventDefault();
    errorMsg = '';
    if (originPoolId && destinationPoolId && originPoolId === destinationPoolId) {
      schedules = [];
      errorMsg = 'Pool asal dan pool tujuan harus berbeda.';
      return;
    }
    loading = true;
    try {
      const qs = new URLSearchParams();
      if (originPoolId) qs.set('origin_pool_id', originPoolId);
      if (destinationPoolId) qs.set('destination_pool_id', destinationPoolId);
      if (departureDate) qs.set('date', departureDate);
      if (fleetClassId) qs.set('fleet_class_id', fleetClassId);
      if (passengersFilter) qs.set('passengers', passengersFilter);

      const res = await api.get<{ schedules: Schedule[] }>(`/api/public/schedules?${qs.toString()}`);
      schedules = res.schedules || [];
    } catch (err: any) {
      errorMsg = err?.message || 'Gagal memuat jadwal keberangkatan.';
    } finally {
      loading = false;
    }
  }

  async function pickQuickDate(iso: string) {
    departureDate = iso;
    activeSchedule = null;
    await searchSchedules();
  }

  async function loadScheduleById(id: number) {
    loadingSeats = true;
    try {
      const res = await api.get<{ schedule: Schedule; occupied_seats: string[] }>(`/api/public/schedules/${id}/seats`);
      activeSchedule = res.schedule;
      occupiedSeats = res.occupied_seats || [];
      selectedSeats = [];
      seatPassengers = {};
    } catch (err: any) {
      submitError = err?.message || 'Gagal memuat denah kursi.';
    } finally {
      loadingSeats = false;
    }
  }

  async function selectSchedule(s: Schedule) {
    createdBooking = null;
    createdSeats = [];
    submitError = '';
    await loadScheduleById(s.id);
    setTimeout(() => {
      document.getElementById('seat-picker-panel')?.scrollIntoView({ behavior: 'smooth', block: 'start' });
    }, 60);
  }

  function toggleSeat(code: string) {
    if (selectedSeats.includes(code)) {
      selectedSeats = selectedSeats.filter((s) => s !== code);
      const next = { ...seatPassengers };
      delete next[code];
      seatPassengers = next;
    } else {
      if (selectedSeats.length >= 6) {
        submitError = 'Maksimal 6 kursi dalam satu transaksi.';
        return;
      }
      submitError = '';
      selectedSeats = [...selectedSeats, code];
      seatPassengers = {
        ...seatPassengers,
        [code]: {
          name: selectedSeats.length === 1 ? passengerName : '',
          phone: selectedSeats.length === 1 ? passengerPhone : '',
        },
      };
    }
  }

  function syncFirstPassenger() {
    if (selectedSeats.length === 0) return;
    const firstCode = selectedSeats[0];
    seatPassengers = {
      ...seatPassengers,
      [firstCode]: { name: passengerName, phone: passengerPhone },
    };
  }

  const totalPrice = $derived((activeSchedule?.price || 0) * selectedSeats.length);

  async function submitBooking(e: Event) {
    e.preventDefault();
    if (!activeSchedule) return;
    if (selectedSeats.length === 0) {
      submitError = 'Pilih minimal 1 kursi pada denah kabin.';
      return;
    }
    submitting = true;
    submitError = '';
    try {
      const seatsPayload = selectedSeats.map((code, idx) => {
        const entry = seatPassengers[code];
        const fallbackName = idx === 0 ? passengerName : `${passengerName} (${code})`;
        return {
          seat_number: code,
          passenger_name: (entry?.name || '').trim() || fallbackName,
          passenger_phone: (entry?.phone || '').trim() || passengerPhone,
        };
      });

      const res = await api.post<{ booking: Booking; seats: BookingSeat[] }>('/api/public/bookings', {
        schedule_id: activeSchedule.id,
        passenger_name: passengerName,
        passenger_phone: passengerPhone,
        passenger_email: passengerEmail,
        pickup_notes: pickupNotes,
        payment_method: paymentMethod,
        pay_now: false,
        seats: seatsPayload,
      });
      createdBooking = res.booking;
      createdSeats = res.seats || [];
      proofSenderName = passengerName;
      proofReferenceNo = '';
      proofError = '';
      proofSuccess = '';
      await searchSchedules();
      setTimeout(() => {
        document.getElementById('booking-success-card')?.scrollIntoView({ behavior: 'smooth', block: 'start' });
      }, 60);
    } catch (err: any) {
      submitError = err?.message || 'Gagal memproses pemesanan tiket.';
      if (activeSchedule) {
        await loadScheduleById(activeSchedule.id);
      }
    } finally {
      submitting = false;
    }
  }

  function swapPools() {
    const tmp = originPoolId;
    originPoolId = destinationPoolId;
    destinationPoolId = tmp;
  }

  async function copyBookingCode(code: string) {
    try {
      await navigator.clipboard.writeText(code);
      copiedCode = true;
      setTimeout(() => (copiedCode = false), 2000);
    } catch {
      // ignore
    }
  }

  async function submitPaymentProof(e: Event) {
    e.preventDefault();
    if (!createdBooking) return;
    confirmingProof = true;
    proofError = '';
    proofSuccess = '';
    try {
      const method = createdBooking.payment_method === 'transfer' ? 'transfer' : 'qris';
      const res = await api.post<{ booking: Booking; seats: BookingSeat[] }>(
        `/api/public/bookings/${encodeURIComponent(createdBooking.booking_code)}/confirm-payment`,
        {
          payment_method: method,
          sender_name: proofSenderName,
          reference_no: proofReferenceNo,
        }
      );
      createdBooking = res.booking;
      createdSeats = res.seats || [];
      proofSuccess = 'Konfirmasi pembayaran diterima! Menunggu verifikasi admin pool/keuangan.';
    } catch (err: any) {
      proofError = err?.message || 'Gagal mengirim konfirmasi pembayaran.';
    } finally {
      confirmingProof = false;
    }
  }

  async function refreshBookingStatus() {
    if (!createdBooking) return;
    refreshingTicket = true;
    try {
      const res = await api.get<{ booking: Booking; seats: BookingSeat[] }>(
        `/api/public/bookings/${encodeURIComponent(createdBooking.booking_code)}`
      );
      createdBooking = res.booking;
      createdSeats = res.seats || [];
    } finally {
      refreshingTicket = false;
    }
  }
</script>

<!-- Dark Forest Sub-Hero -->
<div class="relative overflow-hidden bg-[#0C2922] text-white border-b border-white/10 no-print">
  <img
    src={cabinCaptainImg}
    alt=""
    aria-hidden="true"
    class="absolute inset-0 w-full h-full object-cover object-center opacity-25 scale-[1.02]"
  />
  <div class="absolute inset-0 bg-gradient-to-r from-[#0C2922]/95 via-[#0C2922]/85 to-[#0C2922]/60"></div>
  <div class="absolute inset-0 bg-forest-grid opacity-70 pointer-events-none"></div>

  <div class="relative z-10 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pt-8 pb-14 sm:pt-10 sm:pb-16">
    <div class="flex flex-col md:flex-row md:items-end justify-between gap-5">
      <div class="space-y-1.5">
        <span class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-white/10 border border-white/15 font-mono text-[11px] uppercase tracking-[0.12em] font-semibold text-[#E5A93C]">
          Reservasi Kursi Live
        </span>
        <h1 class="text-3xl sm:text-4xl font-bold text-white tracking-[-0.03em]">
          Pilih Jadwal &amp; Kursi Kabin
        </h1>
      </div>

      <!-- Step Progress Indicator -->
      <div class="flex items-center gap-2 bg-white/10 backdrop-blur-sm border border-white/15 rounded-xl px-4 py-2.5 text-xs font-mono">
        {#each [
          { n: 1, label: 'Jadwal' },
          { n: 2, label: 'Kursi' },
          { n: 3, label: 'Bayar' },
          { n: 4, label: 'E-Ticket' },
        ] as st, i}
          <span class="inline-flex items-center gap-1.5 {currentStep >= st.n ? 'text-white font-bold' : 'text-emerald-200/50'}">
            <span class="w-5 h-5 rounded-full flex items-center justify-center text-[10px] {currentStep >= st.n ? 'bg-[#C8832B] text-white' : 'bg-white/10'}">
              {st.n}
            </span>
            <span class="hidden sm:inline">{st.label}</span>
          </span>
          {#if i < 3}
            <span class="text-white/25">/</span>
          {/if}
        {/each}
      </div>
    </div>
  </div>
</div>

<!-- Main Workspace -->
<div class="bg-[#FAF8F4] min-h-[65vh]">
  <div class="relative z-20 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 -mt-8 pb-16 space-y-6">
    <!-- Floating Search Dock -->
    <form onsubmit={searchSchedules} class="bg-white rounded-2xl border border-[#DFDBD2] p-4 sm:p-5 shadow-lg space-y-4 no-print">
      <div class="grid grid-cols-1 lg:grid-cols-12 gap-3 items-end">
        <div class="lg:col-span-3">
          <label class="block text-[11px] font-mono uppercase tracking-wider font-semibold text-[#445B55] mb-1.5" for="b_orig">
            Pool Keberangkatan
          </label>
          <select
            id="b_orig"
            bind:value={originPoolId}
            class="w-full px-3.5 py-3 rounded-xl bg-[#FAF8F4] border border-[#DFDBD2] text-sm font-semibold text-[#0C2922] focus:border-[#0C2922] focus:bg-white focus:outline-none"
          >
            <option value="">Semua Pool Asal</option>
            {#each pools as p}
              <option value={String(p.id)}>{p.city} ({p.name})</option>
            {/each}
          </select>
        </div>

        <div class="lg:col-span-1 flex justify-center">
          <button
            type="button"
            onclick={swapPools}
            title="Tukar pool"
            class="w-11 h-11 rounded-xl border border-[#DFDBD2] bg-[#FAF8F4] hover:bg-[#0C2922] hover:text-white flex items-center justify-center transition-colors cursor-pointer"
          >
            <ArrowUpDown class="w-4 h-4" />
          </button>
        </div>

        <div class="lg:col-span-3">
          <label class="block text-[11px] font-mono uppercase tracking-wider font-semibold text-[#445B55] mb-1.5" for="b_dest">
            Pool Tujuan
          </label>
          <select
            id="b_dest"
            bind:value={destinationPoolId}
            class="w-full px-3.5 py-3 rounded-xl bg-[#FAF8F4] border border-[#DFDBD2] text-sm font-semibold text-[#0C2922] focus:border-[#0C2922] focus:bg-white focus:outline-none"
          >
            <option value="">Semua Pool Tujuan</option>
            {#each pools as p}
              <option value={String(p.id)}>{p.city} ({p.name})</option>
            {/each}
          </select>
        </div>

        <div class="lg:col-span-2">
          <label class="block text-[11px] font-mono uppercase tracking-wider font-semibold text-[#445B55] mb-1.5" for="b_date">
            Tanggal Berangkat
          </label>
          <input
            id="b_date"
            type="date"
            bind:value={departureDate}
            class="w-full px-3 py-3 rounded-xl bg-[#FAF8F4] border border-[#DFDBD2] text-sm font-semibold text-[#0C2922] focus:border-[#0C2922] focus:bg-white focus:outline-none"
          />
        </div>

        <div class="lg:col-span-1">
          <label class="block text-[11px] font-mono uppercase tracking-wider font-semibold text-[#445B55] mb-1.5" for="b_pax">
            Kursi
          </label>
          <select
            id="b_pax"
            bind:value={passengersFilter}
            class="w-full px-2.5 py-3 rounded-xl bg-[#FAF8F4] border border-[#DFDBD2] text-sm font-semibold text-[#0C2922] focus:border-[#0C2922] focus:bg-white focus:outline-none"
          >
            <option value="1">1</option>
            <option value="2">2</option>
            <option value="3">3</option>
            <option value="4">4</option>
          </select>
        </div>

        <div class="lg:col-span-2">
          <button
            type="submit"
            class="w-full py-3.5 px-5 rounded-xl bg-[#C8832B] hover:bg-[#A6691B] text-white font-bold text-sm cursor-pointer transition-colors flex items-center justify-center gap-2"
          >
            <Search class="w-4 h-4" />
            <span>Cari Jadwal</span>
          </button>
        </div>
      </div>

      <!-- Quick Dates + Class Filter Chips -->
      <div class="pt-3 border-t border-[#EFECE5] flex flex-wrap items-center justify-between gap-3">
        <div class="flex flex-wrap items-center gap-2">
          {#each quickDates as qd}
            <button
              type="button"
              onclick={() => pickQuickDate(qd.iso)}
              class="px-3 py-1.5 rounded-xl border text-xs font-semibold transition-colors cursor-pointer {departureDate === qd.iso
                ? 'bg-[#0C2922] border-[#0C2922] text-white'
                : 'bg-[#FAF8F4] border-[#DFDBD2] text-[#0C2922] hover:border-[#0C2922]'}"
            >
              {qd.label} <span class="opacity-70 font-normal ml-1">{qd.sub}</span>
            </button>
          {/each}
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <select
            bind:value={fleetClassId}
            onchange={() => searchSchedules()}
            aria-label="Filter kelas armada"
            class="px-3 py-1.5 rounded-xl border border-[#DFDBD2] bg-[#FAF8F4] text-xs font-semibold text-[#0C2922]"
          >
            <option value="">Semua Kelas Kabin</option>
            {#each fleetClasses as fc}
              <option value={String(fc.id)}>{fc.name}</option>
            {/each}
          </select>

          <select
            bind:value={sortBy}
            aria-label="Urutkan jadwal"
            class="px-3 py-1.5 rounded-xl border border-[#DFDBD2] bg-[#FAF8F4] text-xs font-semibold text-[#0C2922]"
          >
            <option value="earliest">Berangkat Paling Awal</option>
            <option value="cheapest">Harga Termurah</option>
          </select>
        </div>
      </div>
    </form>

    {#if createdBooking}
      <!-- Perforated Reservation & Payment Verification Card -->
      <div id="booking-success-card" class="bg-white rounded-2xl border-2 border-[#0C2922] shadow-xl overflow-hidden">
        <div class="bg-[#0C2922] text-white px-6 py-4 flex flex-wrap items-center justify-between gap-4">
          <div class="flex items-center gap-3">
            <div class="w-9 h-9 rounded-xl {createdBooking.payment_status === 'paid' ? 'bg-emerald-500/20 text-emerald-300' : 'bg-amber-500/20 text-[#E5A93C]'} flex items-center justify-center">
              <CheckCircle2 class="w-5 h-5" />
            </div>
            <div>
              <div class="text-xs font-mono uppercase tracking-wider {createdBooking.payment_status === 'paid' ? 'text-emerald-300' : 'text-[#E5A93C]'}">
                {#if createdBooking.payment_status === 'paid'}
                  Pembayaran Lunas &bull; Siap Boarding
                {:else if createdBooking.payment_status === 'pending_verification'}
                  Konfirmasi Diterima &bull; Menunggu Verifikasi Admin
                {:else}
                  Kursi Dikunci Sementara &bull; Menunggu Pembayaran
                {/if}
              </div>
              <div class="text-xl font-bold font-mono tracking-tight">{createdBooking.booking_code}</div>
            </div>
          </div>
          <div class="flex flex-wrap gap-2 no-print">
            <button
              type="button"
              onclick={refreshBookingStatus}
              disabled={refreshingTicket}
              class="px-3 py-2 rounded-xl bg-white/10 hover:bg-white/20 text-xs font-semibold inline-flex items-center gap-1.5 cursor-pointer"
            >
              {refreshingTicket ? 'Mengecek…' : 'Cek Status Terbaru'}
            </button>
            <button
              type="button"
              onclick={() => copyBookingCode(createdBooking!.booking_code)}
              class="px-3 py-2 rounded-xl bg-white/10 hover:bg-white/20 text-xs font-semibold inline-flex items-center gap-1.5 cursor-pointer"
            >
              {#if copiedCode}
                <Check class="w-3.5 h-3.5 text-emerald-300" /> Disalin
              {:else}
                <Copy class="w-3.5 h-3.5" /> Salin Kode
              {/if}
            </button>
            <a
              href={`/api/public/bookings/${encodeURIComponent(createdBooking.booking_code)}/pdf`}
              target="_blank"
              rel="noopener"
              class="px-4 py-2 rounded-xl bg-[#C8832B] hover:bg-[#A6691B] text-white text-xs font-bold inline-flex items-center gap-1.5"
            >
              <Printer class="w-3.5 h-3.5" /> Unduh Slip / PDF
            </a>
          </div>
        </div>

        <div class="p-6 grid lg:grid-cols-12 gap-6 items-start">
          <div class="lg:col-span-8 space-y-5">
            <div class="grid sm:grid-cols-3 gap-4 pb-5 border-b border-dashed border-[#DFDBD2]">
              <div>
                <div class="text-[11px] font-mono uppercase text-[#445B55]">Keberangkatan</div>
                <div class="text-lg font-bold text-[#0C2922] mt-0.5">{createdBooking.origin_city}</div>
                <div class="text-xs text-[#445B55]">{createdBooking.origin_pool_name}</div>
                <div class="font-mono text-sm font-bold text-[#C8832B] mt-1">
                  {formatDateID(createdBooking.departure_date)} &bull; {createdBooking.departure_time} WIB
                </div>
              </div>
              <div>
                <div class="text-[11px] font-mono uppercase text-[#445B55]">Tujuan</div>
                <div class="text-lg font-bold text-[#0C2922] mt-0.5">{createdBooking.destination_city}</div>
                <div class="text-xs text-[#445B55]">{createdBooking.destination_pool_name}</div>
                <div class="font-mono text-xs text-[#445B55] mt-1">
                  Tiba {createdBooking.arrival_time} WIB &bull; {createdBooking.boarding_gate || 'Peron 1'}
                </div>
              </div>
              <div>
                <div class="text-[11px] font-mono uppercase text-[#445B55]">Kursi &amp; Tagihan</div>
                <div class="text-lg font-bold text-[#0C2922] font-mono mt-0.5">Kursi {createdBooking.seat_numbers}</div>
                <div class="text-xs text-[#445B55]">{createdBooking.fleet_class_name}</div>
                <div class="font-mono text-sm font-bold text-[#0C2922] mt-1 tabular-nums">
                  {formatIDR(createdBooking.total_amount)} ({createdBooking.payment_method.toUpperCase()})
                </div>
              </div>
            </div>

            <div class="space-y-2">
              <div class="text-xs font-mono uppercase text-[#445B55] font-semibold">Penumpang Terdaftar</div>
              <div class="flex flex-wrap gap-2">
                {#each createdSeats as seat}
                  <div class="px-3 py-2 rounded-xl bg-[#FAF8F4] border border-[#DFDBD2] flex items-center gap-2.5 text-xs">
                    <span class="px-2 py-0.5 rounded bg-[#0C2922] text-white font-mono font-bold">{seat.seat_number}</span>
                    <span class="font-semibold text-[#0C2922]">{seat.passenger_name}</span>
                  </div>
                {/each}
              </div>
            </div>

            {#if createdBooking.payment_status === 'unpaid'}
              <div class="rounded-2xl bg-amber-50/80 border border-amber-200 p-4 space-y-3 text-xs text-[#0C2922]">
                {#if createdBooking.payment_method === 'cash'}
                  <div class="font-bold text-amber-900">Pembayaran Tunai di Loket Pool</div>
                  <p class="text-amber-900/80">
                    Tunjukkan kode booking <strong class="font-mono">{createdBooking.booking_code}</strong> atau QR di samping kepada petugas loket pool asal minimal 30 menit sebelum keberangkatan untuk pelunasan sebesar <strong class="tabular-nums">{formatIDR(createdBooking.total_amount)}</strong>.
                  </p>
                {:else}
                  <div class="flex flex-wrap items-start justify-between gap-4">
                    <div class="space-y-1 flex-1">
                      <div class="font-bold text-amber-900">
                        Instruksi Pembayaran {createdBooking.payment_method === 'qris' ? 'QRIS' : 'Transfer Bank'}
                      </div>
                      <p class="text-amber-900/85">
                        Transfer / bayar tepat sebesar <strong class="font-mono tabular-nums">{formatIDR(createdBooking.total_amount)}</strong>
                        {#if company?.bank_account_number}
                          ke <strong>{company.bank_name}</strong> rek. <strong class="font-mono">{company.bank_account_number}</strong> a.n. {company.bank_account_holder}
                        {/if}
                        dengan catatan kode <strong class="font-mono">{createdBooking.booking_code}</strong>.
                      </p>
                    </div>
                  </div>

                  <form onsubmit={submitPaymentProof} class="pt-3 border-t border-amber-200/80 grid sm:grid-cols-12 gap-2.5 items-end">
                    <div class="sm:col-span-5">
                      <label for="pf-name" class="block text-[11px] font-semibold text-amber-900 mb-1">Nama Pengirim / Akun</label>
                      <input id="pf-name" type="text" required bind:value={proofSenderName} placeholder="Nama sesuai rekening/ewallet" class="w-full px-3 py-2 rounded-xl border border-amber-300 bg-white text-xs" />
                    </div>
                    <div class="sm:col-span-4">
                      <label for="pf-ref" class="block text-[11px] font-semibold text-amber-900 mb-1">No. Referensi / Ref Transaksi</label>
                      <input id="pf-ref" type="text" required bind:value={proofReferenceNo} placeholder="Mis. TRF-88291 / RRN" class="w-full px-3 py-2 rounded-xl border border-amber-300 bg-white text-xs font-mono" />
                    </div>
                    <div class="sm:col-span-3">
                      <button type="submit" disabled={confirmingProof} class="w-full px-3 py-2 rounded-xl bg-[#0C2922] hover:bg-[#143D33] text-white font-bold text-xs cursor-pointer">
                        {confirmingProof ? 'Mengirim…' : 'Konfirmasi Bayar'}
                      </button>
                    </div>
                  </form>
                  {#if proofError}
                    <p class="text-xs text-rose-700 font-semibold">{proofError}</p>
                  {/if}
                {/if}
              </div>
            {:else if createdBooking.payment_status === 'pending_verification'}
              <div class="rounded-2xl bg-sky-50 border border-sky-200 p-4 text-xs text-sky-900 space-y-1">
                <div class="font-bold">Konfirmasi Pembayaran Terkirim — Menunggu Verifikasi Admin</div>
                <p>Tim loket/keuangan sedang memverifikasi transaksi Anda. Klik <strong>Cek Status Terbaru</strong> atau buka halaman <strong>Cek E-Ticket</strong> beberapa saat lagi.</p>
                {#if proofSuccess}<p class="font-semibold text-emerald-800">{proofSuccess}</p>{/if}
              </div>
            {/if}
          </div>

          <div class="lg:col-span-4 flex flex-col items-center justify-center border-t lg:border-t-0 lg:border-l border-dashed border-[#DFDBD2] pt-5 lg:pt-0 lg:pl-6 space-y-3">
            <TicketQrSvg
              value={`${typeof window !== 'undefined' ? window.location.origin : ''}/cek-tiket/${encodeURIComponent(createdBooking.booking_code)}`}
              code={createdBooking.booking_code}
            />
            <BarcodeSvg code={createdBooking.booking_code} />
            <div class="text-[11px] text-center text-[#445B55]">
              {createdBooking.payment_status === 'paid' ? 'QR Boarding Aktif' : 'QR Referensi Kode Booking'}
            </div>
            <button
              type="button"
              onclick={() => navigate(`/cek-tiket/${encodeURIComponent(createdBooking!.booking_code)}`)}
              class="text-xs font-bold text-[#C8832B] hover:underline cursor-pointer bg-transparent border-0 no-print"
            >
              Buka Halaman E-Ticket &rarr;
            </button>
          </div>
        </div>
      </div>
    {/if}

    <!-- Schedule Results & Interactive Seat Picker Split -->
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
      <!-- Schedule List -->
      <div class={activeSchedule ? 'lg:col-span-5 space-y-3' : 'lg:col-span-12 space-y-3'}>
        <div class="flex items-center justify-between px-1">
          <h2 class="text-lg font-bold text-[#0C2922]">
            Jadwal Keberangkatan ({formatDateID(departureDate)})
          </h2>
          <span class="text-xs font-mono text-[#445B55] tabular-nums">{sortedSchedules.length} trip tersedia</span>
        </div>

        {#if errorMsg}
          <div class="rounded-2xl bg-rose-50 border border-rose-200 p-4 text-sm text-rose-700">{errorMsg}</div>
        {/if}

        {#if loading}
          <div class="rounded-2xl bg-white border border-[#DFDBD2] p-8 text-sm text-[#445B55]">Mencari jadwal shuttle…</div>
        {:else if sortedSchedules.length === 0}
          <div class="rounded-2xl bg-white border border-[#DFDBD2] p-8 text-center space-y-2">
            <p class="font-bold text-[#0C2922]">Tidak ada jadwal keberangkatan yang sesuai filter</p>
            <p class="text-xs text-[#445B55]">
              Coba pilih tanggal lain (Besok / Lusa) atau kosongkan filter pool asal dan tujuan.
            </p>
          </div>
        {:else}
          <div class="grid gap-3.5 {activeSchedule ? 'grid-cols-1' : 'md:grid-cols-2'}">
            {#each sortedSchedules as s}
              {@const isSelected = activeSchedule?.id === s.id}
              {@const occPct = s.total_seats > 0 ? Math.round((s.booked_seats / s.total_seats) * 100) : 0}
              <div
                class="rounded-2xl border p-5 transition-all bg-white {isSelected
                  ? 'border-2 border-[#C8832B] shadow-lg'
                  : 'border-[#DFDBD2] hover:border-[#0C2922]/40 shadow-xs'}"
              >
                <div class="flex items-start justify-between gap-3">
                  <div class="flex items-center gap-3">
                    <div class="text-center">
                      <div class="font-mono text-2xl font-extrabold text-[#0C2922] leading-none tabular-nums">
                        {s.departure_time}
                      </div>
                      <div class="text-[10px] font-mono text-[#445B55] mt-1">{s.origin_pool_code}</div>
                    </div>

                    <div class="flex flex-col items-center px-2">
                      <span class="text-[10px] font-mono text-[#445B55]">{formatDuration(s.duration_minutes)}</span>
                      <div class="w-16 h-[2px] bg-[#DFDBD2] relative my-1">
                        <span class="w-1.5 h-1.5 rounded-full bg-[#C8832B] absolute -right-0.5 -top-[2px]"></span>
                      </div>
                      <span class="text-[10px] text-[#445B55]">{s.distance_km} km</span>
                    </div>

                    <div class="text-center">
                      <div class="font-mono text-lg font-bold text-[#445B55] leading-none tabular-nums">
                        {s.arrival_time}
                      </div>
                      <div class="text-[10px] font-mono text-[#445B55] mt-1">{s.destination_pool_code}</div>
                    </div>
                  </div>

                  <span class="px-2.5 py-1 rounded-lg bg-[#FAF8F4] border border-[#DFDBD2] font-mono text-[10px] font-bold text-[#0C2922]">
                    {s.fleet_class_code}
                  </span>
                </div>

                <div class="mt-3 pt-3 border-t border-[#EFECE5] text-xs text-[#445B55] space-y-1">
                  <div class="font-semibold text-[#0C2922]">{s.origin_pool_name} &rarr; {s.destination_pool_name}</div>
                  <div class="flex flex-wrap items-center gap-2 text-[11px]">
                    <span class="inline-flex items-center gap-1"><Bus class="w-3 h-3 text-[#C8832B]" /> {s.fleet_class_name}</span>
                    {#if s.vehicle_plate}
                      <span class="font-mono bg-[#FAF8F4] px-1.5 py-0.5 rounded border border-[#E5E1D8]">{s.vehicle_plate}</span>
                    {/if}
                    <span>&bull; {s.boarding_gate}</span>
                  </div>
                </div>

                <div class="mt-4 pt-3 border-t border-[#EFECE5] flex items-center justify-between gap-3">
                  <div class="flex items-center gap-4">
                    <div>
                      <div class="text-[10px] font-mono uppercase text-[#445B55]">Per Kursi</div>
                      <div class="text-lg font-extrabold text-[#C8832B] tabular-nums">{formatIDR(s.price)}</div>
                    </div>
                    <div class="w-24">
                      <div class="flex justify-between text-[10px] font-mono text-[#445B55] mb-1">
                        <span class="font-bold text-[#0C2922]">Sisa {s.available_seats}</span>
                        <span>/{s.total_seats}</span>
                      </div>
                      <div class="h-1.5 rounded-full bg-[#EFECE5] overflow-hidden">
                        <div class="h-full bg-[#0C2922] rounded-full" style={`width: ${occPct}%`}></div>
                      </div>
                    </div>
                  </div>

                  <button
                    type="button"
                    onclick={() => selectSchedule(s)}
                    class="px-4 py-2.5 rounded-xl text-xs font-bold inline-flex items-center gap-1.5 cursor-pointer transition-colors {isSelected
                      ? 'bg-[#C8832B] text-white'
                      : 'bg-[#0C2922] hover:bg-[#C8832B] text-white'}"
                  >
                    <Armchair class="w-3.5 h-3.5" />
                    <span>{isSelected ? 'Sedang Dipilih' : 'Pilih Kursi'}</span>
                  </button>
                </div>
              </div>
            {/each}
          </div>
        {/if}
      </div>

      <!-- Interactive Cabin Seat Picker & Checkout Panel -->
      {#if activeSchedule}
        <div id="seat-picker-panel" class="lg:col-span-7 bg-white rounded-2xl border-2 border-[#0C2922] shadow-xl overflow-hidden">
          <div class="bg-[#0C2922] text-white px-6 py-4 flex items-start justify-between gap-4">
            <div>
              <div class="text-[11px] font-mono uppercase tracking-wider text-[#E5A93C]">
                {activeSchedule.schedule_code} &bull; {activeSchedule.fleet_class_name}
              </div>
              <h2 class="text-xl font-bold mt-0.5">
                {activeSchedule.origin_city} &rarr; {activeSchedule.destination_city} ({activeSchedule.departure_time} WIB)
              </h2>
              <p class="text-xs text-emerald-100/75 mt-0.5">
                {activeSchedule.origin_pool_name} &rarr; {activeSchedule.destination_pool_name} &bull; {activeSchedule.amenities}
              </p>
            </div>
            <button
              type="button"
              onclick={() => (activeSchedule = null)}
              class="p-1.5 rounded-lg bg-white/10 hover:bg-white/20 text-white cursor-pointer"
              aria-label="Tutup pilihan kursi"
            >
              <X class="w-4 h-4" />
            </button>
          </div>

          <div class="p-5 sm:p-6 grid md:grid-cols-12 gap-6 items-start">
            <!-- Left: Cabin Seat Map -->
            <div class="md:col-span-5 space-y-4">
              {#if loadingSeats}
                <div class="rounded-2xl border border-[#DFDBD2] p-8 text-center text-xs text-[#445B55]">
                  Memuat denah kursi kabin…
                </div>
              {:else}
                <SeatMap
                  seatLayoutJson={activeSchedule.seat_layout}
                  occupiedSeats={occupiedSeats}
                  selectedSeats={selectedSeats}
                  onToggle={toggleSeat}
                />
              {/if}

              {#if selectedSeats.length > 0}
                <div class="rounded-xl bg-[#FAF8F4] border border-[#DFDBD2] p-3.5 space-y-2">
                  <div class="text-[11px] font-mono uppercase text-[#445B55] font-semibold">
                    Kursi Dipilih ({selectedSeats.length})
                  </div>
                  <div class="flex flex-wrap gap-1.5">
                    {#each selectedSeats as sc}
                      <button
                        type="button"
                        onclick={() => toggleSeat(sc)}
                        class="px-2.5 py-1 rounded-lg bg-[#C8832B] text-white font-mono text-xs font-bold inline-flex items-center gap-1 cursor-pointer"
                      >
                        <span>{sc}</span>
                        <X class="w-3 h-3" />
                      </button>
                    {/each}
                  </div>
                </div>
              {/if}
            </div>

            <!-- Right: Passenger Data & Realistic Checkout -->
            <form onsubmit={submitBooking} class="md:col-span-7 space-y-4">
              <div class="rounded-xl bg-[#FAF8F4] border border-[#DFDBD2] p-4 space-y-3">
                <div class="flex items-center gap-2 text-xs font-bold text-[#0C2922] uppercase font-mono">
                  <User class="w-3.5 h-3.5 text-[#C8832B]" />
                  <span>1. Data Pemesan &amp; Kontak</span>
                </div>

                <div class="grid sm:grid-cols-2 gap-3">
                  <div>
                    <label for="p-name" class="block text-[11px] font-semibold text-[#445B55] mb-1">Nama Lengkap *</label>
                    <input
                      id="p-name"
                      type="text"
                      required
                      bind:value={passengerName}
                      oninput={syncFirstPassenger}
                      placeholder="Sesuai KTP / identitas"
                      class="w-full px-3 py-2.5 rounded-xl bg-white border border-[#DFDBD2] text-sm focus:border-[#0C2922] focus:outline-none"
                    />
                  </div>
                  <div>
                    <label for="p-phone" class="block text-[11px] font-semibold text-[#445B55] mb-1">No. WhatsApp / HP *</label>
                    <input
                      id="p-phone"
                      type="tel"
                      required
                      bind:value={passengerPhone}
                      oninput={syncFirstPassenger}
                      placeholder="0812xxxxxxxx"
                      class="w-full px-3 py-2.5 rounded-xl bg-white border border-[#DFDBD2] text-sm focus:border-[#0C2922] focus:outline-none"
                    />
                  </div>
                </div>

                <div class="grid sm:grid-cols-2 gap-3">
                  <div>
                    <label for="p-email" class="block text-[11px] font-semibold text-[#445B55] mb-1">Email E-Ticket</label>
                    <input
                      id="p-email"
                      type="email"
                      bind:value={passengerEmail}
                      placeholder="nama@email.com"
                      class="w-full px-3 py-2.5 rounded-xl bg-white border border-[#DFDBD2] text-sm focus:border-[#0C2922] focus:outline-none"
                    />
                  </div>
                  <div>
                    <label for="p-notes" class="block text-[11px] font-semibold text-[#445B55] mb-1">Catatan Bagasi / Jemput</label>
                    <input
                      id="p-notes"
                      type="text"
                      bind:value={pickupNotes}
                      placeholder="Mis. bawa 1 koper kabin"
                      class="w-full px-3 py-2.5 rounded-xl bg-white border border-[#DFDBD2] text-sm focus:border-[#0C2922] focus:outline-none"
                    />
                  </div>
                </div>
              </div>

              {#if selectedSeats.length > 0}
                <div class="rounded-xl bg-[#FAF8F4] border border-[#DFDBD2] p-4 space-y-2.5">
                  <div class="text-xs font-bold text-[#0C2922] uppercase font-mono">
                    2. Nama Penumpang Per Kursi
                  </div>
                  {#each selectedSeats as seatCode, idx}
                    <div class="grid grid-cols-12 gap-2 items-center">
                      <span class="col-span-3 px-2 py-2 rounded-lg bg-[#0C2922] text-white font-mono text-xs font-bold text-center">
                        Kursi {seatCode}
                      </span>
                      <input
                        type="text"
                        class="col-span-5 px-2.5 py-2 rounded-lg bg-white border border-[#DFDBD2] text-xs"
                        placeholder={idx === 0 ? passengerName || 'Nama penumpang' : `Penumpang ${seatCode}`}
                        value={seatPassengers[seatCode]?.name || ''}
                        oninput={(ev) => {
                          const val = (ev.currentTarget as HTMLInputElement).value;
                          seatPassengers = {
                            ...seatPassengers,
                            [seatCode]: { ...(seatPassengers[seatCode] || { phone: '' }), name: val },
                          };
                        }}
                      />
                      <input
                        type="tel"
                        class="col-span-4 px-2.5 py-2 rounded-lg bg-white border border-[#DFDBD2] text-xs"
                        placeholder="No. HP (opsional)"
                        value={seatPassengers[seatCode]?.phone || ''}
                        oninput={(ev) => {
                          const val = (ev.currentTarget as HTMLInputElement).value;
                          seatPassengers = {
                            ...seatPassengers,
                            [seatCode]: { ...(seatPassengers[seatCode] || { name: '' }), phone: val },
                          };
                        }}
                      />
                    </div>
                  {/each}
                </div>
              {/if}

              <!-- Payment Selector -->
              <div class="rounded-xl bg-[#FAF8F4] border border-[#DFDBD2] p-4 space-y-3">
                <div class="text-xs font-bold text-[#0C2922] uppercase font-mono">
                  3. Metode Pembayaran
                </div>
                <div class="grid grid-cols-3 gap-2">
                  <button
                    type="button"
                    onclick={() => (paymentMethod = 'qris')}
                    class="p-3 rounded-xl border text-left transition-all cursor-pointer {paymentMethod === 'qris'
                      ? 'bg-[#0C2922] border-[#0C2922] text-white'
                      : 'bg-white border-[#DFDBD2] text-[#0C2922]'}"
                  >
                    <QrCode class="w-4 h-4 mb-1.5 {paymentMethod === 'qris' ? 'text-[#E5A93C]' : 'text-[#C8832B]'}" />
                    <div class="text-xs font-bold">QRIS</div>
                    <div class="text-[10px] opacity-75">Verifikasi admin</div>
                  </button>

                  <button
                    type="button"
                    onclick={() => (paymentMethod = 'transfer')}
                    class="p-3 rounded-xl border text-left transition-all cursor-pointer {paymentMethod === 'transfer'
                      ? 'bg-[#0C2922] border-[#0C2922] text-white'
                      : 'bg-white border-[#DFDBD2] text-[#0C2922]'}"
                  >
                    <Landmark class="w-4 h-4 mb-1.5 {paymentMethod === 'transfer' ? 'text-[#E5A93C]' : 'text-[#C8832B]'}" />
                    <div class="text-xs font-bold">Transfer Bank</div>
                    <div class="text-[10px] opacity-75">Verifikasi admin</div>
                  </button>

                  <button
                    type="button"
                    onclick={() => (paymentMethod = 'cash')}
                    class="p-3 rounded-xl border text-left transition-all cursor-pointer {paymentMethod === 'cash'
                      ? 'bg-[#0C2922] border-[#0C2922] text-white'
                      : 'bg-white border-[#DFDBD2] text-[#0C2922]'}"
                  >
                    <Wallet class="w-4 h-4 mb-1.5 {paymentMethod === 'cash' ? 'text-[#E5A93C]' : 'text-[#C8832B]'}" />
                    <div class="text-xs font-bold">Bayar di Pool</div>
                    <div class="text-[10px] opacity-75">Tunai loket</div>
                  </button>
                </div>

                {#if paymentMethod === 'qris' || paymentMethod === 'transfer'}
                  <div class="rounded-xl bg-white border border-[#DFDBD2] p-3 text-xs text-[#445B55] space-y-1">
                    <div>
                      Setelah reservasi dibuat, lakukan pembayaran ke <strong class="text-[#0C2922]">{company?.bank_name || 'Bank BCA'}</strong>
                      <span class="font-mono font-bold text-[#0C2922]">{company?.bank_account_number || '7710-2288-9900'}</span>
                      a.n. {company?.bank_account_holder || 'PT Lintas Perjalanan Nusantara'}, lalu kirim nomor referensi agar admin mengonfirmasi tiket Anda.
                    </div>
                  </div>
                {:else}
                  <div class="rounded-xl bg-white border border-[#DFDBD2] p-3 text-xs text-[#445B55]">
                    Kursi akan ditahan sementara. Silakan selesaikan pembayaran tunai di loket pool keberangkatan sebelum jam berangkat.
                  </div>
                {/if}
              </div>

              {#if submitError}
                <div class="rounded-xl bg-rose-50 border border-rose-200 px-4 py-2.5 text-xs text-rose-700 font-medium">
                  {submitError}
                </div>
              {/if}

              <!-- Total & Submit -->
              <div class="pt-2 flex flex-wrap items-center justify-between gap-4 border-t border-[#EFECE5]">
                <div>
                  <div class="text-xs text-[#445B55]">
                    {selectedSeats.length} Kursi &times; {formatIDR(activeSchedule.price)}
                  </div>
                  <div class="text-2xl font-extrabold text-[#0C2922] tabular-nums">{formatIDR(totalPrice)}</div>
                </div>
                <button
                  type="submit"
                  disabled={submitting || selectedSeats.length === 0}
                  class="px-6 py-3.5 rounded-xl bg-[#C8832B] hover:bg-[#A6691B] disabled:opacity-50 text-white font-bold text-sm inline-flex items-center gap-2 cursor-pointer transition-colors shadow-sm"
                >
                  <span>{submitting ? 'Memproses…' : 'Buat Reservasi & Kunci Kursi'}</span>
                  <ArrowRight class="w-4 h-4" />
                </button>
              </div>
            </form>
          </div>
        </div>
      {/if}
    </div>
  </div>
</div>
