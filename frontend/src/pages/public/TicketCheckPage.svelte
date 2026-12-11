<script lang="ts">
  import { onMount } from 'svelte';
  import {
    Search,
    Ticket,
    CheckCircle2,
    Printer,
    Copy,
    Check,
    Share2,
    Bus,
    MapPin,
    Clock,
    Armchair,
  } from '@lucide/svelte';
  import { api, type Booking, type BookingSeat, type CompanySetting } from '../../lib/api';
  import { BOOKING_STATUS_MAP, formatDateID, formatIDR, PAYMENT_STATUS_MAP, todayISO } from '../../lib/format';
  import { navigate } from '../../lib/router.svelte';
  import TicketQrSvg from '../../components/TicketQrSvg.svelte';
  import BarcodeSvg from '../../components/BarcodeSvg.svelte';
  import loungePoolImg from '../../assets/photos/lounge-pool.jpg';

  let { initialCode = '' }: { initialCode?: string } = $props();

  let company = $state<CompanySetting | null>(null);
  let codeInput = $state('');
  let searchEl = $state<HTMLInputElement | null>(null);
  let loading = $state(false);
  let errorMsg = $state('');
  let booking = $state<Booking | null>(null);
  let seats = $state<BookingSeat[]>([]);
  let copiedCode = $state(false);
  let copiedLink = $state(false);
  let proofSenderName = $state('');
  let proofReferenceNo = $state('');
  let confirmingProof = $state(false);
  let proofMsg = $state('');
  let proofErr = $state('');

  const todayTag = todayISO().replaceAll('-', '');
  let sampleCodes = $state<string[]>([]);

  const steps = [
    { key: 'booked', label: 'Booking Dibuat' },
    { key: 'confirmed', label: 'Pembayaran Lunas' },
    { key: 'checked_in', label: 'Check-In di Pool' },
    { key: 'boarded', label: 'Naik Armada' },
    { key: 'completed', label: 'Tiba di Tujuan' },
  ];

  const stepIndex = $derived.by(() => {
    if (!booking) return -1;
    const idx = steps.findIndex((s) => s.key === booking!.status);
    if (idx >= 0) return idx;
    return booking.payment_status === 'paid' ? 1 : 0;
  });

  async function lookup(code: string) {
    const clean = code.trim().toUpperCase();
    if (!clean) return;
    loading = true;
    errorMsg = '';
    try {
      const res = await api.get<{ booking: Booking; seats: BookingSeat[] }>(
        `/api/public/bookings/${encodeURIComponent(clean)}`
      );
      booking = res.booking;
      seats = res.seats || [];
      proofSenderName = res.booking.passenger_name || '';
      proofMsg = '';
      proofErr = '';
    } catch (err: any) {
      booking = null;
      seats = [];
      errorMsg = err?.message || 'Kode booking tidak ditemukan.';
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    if (initialCode) {
      codeInput = initialCode;
      lookup(initialCode);
    }
  });

  onMount(() => {
    api
      .get<{ company: CompanySetting; sample_codes?: { code: string; status: string }[] }>('/api/public/profile')
      .then((prof) => {
        company = prof.company;
        if (prof.sample_codes && prof.sample_codes.length > 0) {
          sampleCodes = prof.sample_codes.map((s) => s.code);
        }
      })
      .catch(() => {
        // ignore
      });
    function onKey(e: KeyboardEvent) {
      if (e.key === '/' && document.activeElement?.tagName !== 'INPUT') {
        e.preventDefault();
        searchEl?.focus();
      }
    }
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  });

  async function submitProof(e: Event) {
    e.preventDefault();
    if (!booking) return;
    confirmingProof = true;
    proofMsg = '';
    proofErr = '';
    try {
      const method = booking.payment_method === 'transfer' ? 'transfer' : 'qris';
      const res = await api.post<{ booking: Booking; seats: BookingSeat[] }>(
        `/api/public/bookings/${encodeURIComponent(booking.booking_code)}/confirm-payment`,
        {
          payment_method: method,
          sender_name: proofSenderName,
          reference_no: proofReferenceNo,
        }
      );
      booking = res.booking;
      seats = res.seats || [];
      proofMsg = 'Konfirmasi pembayaran dikirim! Menunggu verifikasi admin.';
    } catch (err: any) {
      proofErr = err?.message || 'Gagal mengirim konfirmasi pembayaran.';
    } finally {
      confirmingProof = false;
    }
  }

  function handleSubmit(e: Event) {
    e.preventDefault();
    const clean = codeInput.trim().toUpperCase();
    if (!clean) return;
    navigate(`/cek-tiket/${encodeURIComponent(clean)}`);
    lookup(clean);
  }

  function trySample(code: string) {
    codeInput = code;
    navigate(`/cek-tiket/${encodeURIComponent(code)}`);
    lookup(code);
  }

  async function copyCode(code: string) {
    try {
      await navigator.clipboard.writeText(code);
      copiedCode = true;
      setTimeout(() => (copiedCode = false), 2000);
    } catch {
      // ignore
    }
  }

  async function copyShareLink(code: string) {
    try {
      await navigator.clipboard.writeText(`${window.location.origin}/cek-tiket/${encodeURIComponent(code)}`);
      copiedLink = true;
      setTimeout(() => (copiedLink = false), 2000);
    } catch {
      // ignore
    }
  }
</script>

<!-- Dark Forest Sub-Hero -->
<div class="relative overflow-hidden bg-[#0C2922] text-white border-b border-white/10 no-print">
  <img
    src={loungePoolImg}
    alt=""
    aria-hidden="true"
    class="absolute inset-0 w-full h-full object-cover object-center opacity-25 scale-[1.02]"
  />
  <div class="absolute inset-0 bg-gradient-to-r from-[#0C2922]/95 via-[#0C2922]/85 to-[#0C2922]/65"></div>
  <div class="absolute inset-0 bg-forest-grid opacity-70 pointer-events-none"></div>

  <div class="relative z-10 max-w-5xl mx-auto px-4 sm:px-6 lg:px-8 pt-8 pb-14 sm:pt-10 sm:pb-16">
    <div class="space-y-1.5 max-w-2xl">
      <span class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-white/10 border border-white/15 font-mono text-[11px] uppercase tracking-[0.12em] font-semibold text-[#E5A93C]">
        Boarding Pass &amp; QR
      </span>
      <h1 class="text-3xl sm:text-4xl font-bold text-white tracking-[-0.03em]">
        Cek Status Tiket
      </h1>
    </div>
  </div>
</div>

<!-- Floating Search Dock + Boarding Pass -->
<div class="bg-[#FAF8F4] min-h-[60vh]">
  <div class="relative z-20 max-w-5xl mx-auto px-4 sm:px-6 lg:px-8 -mt-8 pb-16 space-y-6">
    <div class="bg-white rounded-2xl border border-[#DFDBD2] p-4 sm:p-5 shadow-lg space-y-3 no-print">
      <form onsubmit={handleSubmit} class="flex flex-col sm:flex-row gap-2.5">
        <div class="relative flex-1 flex items-center">
          <Search class="w-5 h-5 text-[#445B55] absolute left-3.5 pointer-events-none" />
          <input
            bind:this={searchEl}
            type="text"
            bind:value={codeInput}
            placeholder={`Masukkan kode booking (mis. ${sampleCodes[0] || `LNT-${todayTag}-0001`})`}
            class="w-full pl-11 pr-14 py-3 rounded-xl border border-[#DFDBD2] bg-[#FAF8F4] text-sm font-mono font-bold uppercase focus:border-[#0C2922] focus:bg-white focus:outline-none"
          />
          <span class="hidden sm:inline-block absolute right-3 px-2 py-0.5 rounded bg-white border border-[#DFDBD2] font-mono text-[10px] text-[#445B55]">
            /
          </span>
        </div>
        <button
          type="submit"
          disabled={loading}
          class="px-7 py-3 rounded-xl bg-[#C8832B] hover:bg-[#A6691B] text-white font-bold text-sm cursor-pointer transition-colors"
        >
          {loading ? 'Mencari…' : 'Cek E-Ticket'}
        </button>
      </form>

      {#if sampleCodes.length > 0}
        <div class="flex flex-wrap items-center gap-2 text-xs text-[#445B55]">
          <span>Contoh kode booking aktif:</span>
          {#each sampleCodes as code}
            <button
              type="button"
              onclick={() => trySample(code)}
              class="px-2.5 py-1 rounded-lg bg-[#FAF8F4] hover:bg-[#0C2922] hover:text-white border border-[#DFDBD2] font-mono text-[11px] font-semibold text-[#0C2922] cursor-pointer transition-colors"
            >
              {code}
            </button>
          {/each}
        </div>
      {/if}

      {#if errorMsg}
        <div class="rounded-xl bg-rose-50 border border-rose-200 px-4 py-2.5 text-xs text-rose-700 font-medium">
          {errorMsg}
        </div>
      {/if}
    </div>

    {#if booking}
      {@const bStatus = BOOKING_STATUS_MAP[booking.status] || { label: booking.status, cls: '' }}
      {@const pStatus = PAYMENT_STATUS_MAP[booking.payment_status] || { label: booking.payment_status, cls: '' }}

      <div class="bg-white rounded-2xl border border-[#DFDBD2] shadow-md overflow-hidden">
        <!-- Header Bar -->
        <div class="bg-[#0C2922] text-white p-6 flex flex-wrap items-center justify-between gap-4">
          <div class="space-y-1.5">
            <div class="flex flex-wrap items-center gap-2">
              <span class="px-2.5 py-0.5 rounded bg-[#C8832B] text-white font-mono text-[11px] font-bold">
                {booking.fleet_class_name}
              </span>
              <span class={`px-2.5 py-0.5 rounded-full text-[11px] font-semibold border ${bStatus.cls}`}>
                {bStatus.label}
              </span>
              <span class={`px-2.5 py-0.5 rounded-full text-[11px] font-semibold border ${pStatus.cls}`}>
                {pStatus.label}
              </span>
            </div>
            <h2 class="text-2xl sm:text-3xl font-bold font-mono tracking-tight">{booking.booking_code}</h2>
            <p class="text-xs text-emerald-100/75 font-mono">
              Jadwal {booking.schedule_code} &bull; {formatDateID(booking.departure_date)}
            </p>
          </div>

          <div class="flex flex-wrap gap-2 no-print">
            <button
              type="button"
              onclick={() => lookup(booking!.booking_code)}
              class="px-3 py-2 rounded-xl bg-white/10 hover:bg-white/20 text-xs font-semibold inline-flex items-center gap-1.5 cursor-pointer"
            >
              Refresh Status
            </button>
            <button
              type="button"
              onclick={() => copyCode(booking!.booking_code)}
              class="px-3 py-2 rounded-xl bg-white/10 hover:bg-white/20 text-xs font-semibold inline-flex items-center gap-1.5 cursor-pointer"
            >
              {#if copiedCode}<Check class="w-3.5 h-3.5 text-emerald-300" /> Disalin{:else}<Copy class="w-3.5 h-3.5" /> Salin Kode{/if}
            </button>
            <button
              type="button"
              onclick={() => copyShareLink(booking!.booking_code)}
              class="px-3 py-2 rounded-xl bg-white/10 hover:bg-white/20 text-xs font-semibold inline-flex items-center gap-1.5 cursor-pointer"
            >
              {#if copiedLink}<Check class="w-3.5 h-3.5 text-emerald-300" /> Link Disalin{:else}<Share2 class="w-3.5 h-3.5" /> Bagikan{/if}
            </button>
            <a
              href={`/api/public/bookings/${encodeURIComponent(booking.booking_code)}/pdf`}
              target="_blank"
              rel="noopener"
              class="px-4 py-2 rounded-xl bg-[#C8832B] hover:bg-[#A6691B] text-white text-xs font-bold inline-flex items-center gap-1.5"
            >
              <Printer class="w-3.5 h-3.5" /> Unduh PDF
            </a>
          </div>
        </div>

        <!-- 5-Stage Progress Rail -->
        {#if booking.status !== 'cancelled'}
          <div class="px-6 py-5 bg-[#FAF8F4] border-b border-[#EFECE5]">
            <div class="grid grid-cols-2 sm:grid-cols-5 gap-3">
              {#each steps as st, i}
                {@const passed = i <= stepIndex}
                <div class="flex items-center gap-2">
                  <div
                    class="w-7 h-7 rounded-full flex items-center justify-center shrink-0 text-xs font-bold {passed
                      ? 'bg-[#0C2922] text-white'
                      : 'bg-white border border-[#DFDBD2] text-[#445B55]'}"
                  >
                    {#if passed}
                      <CheckCircle2 class="w-4 h-4 text-emerald-300" />
                    {:else}
                      {i + 1}
                    {/if}
                  </div>
                  <span class="text-xs font-semibold {passed ? 'text-[#0C2922]' : 'text-[#445B55]/60'}">
                    {st.label}
                  </span>
                </div>
              {/each}
            </div>
          </div>
        {/if}

        <!-- Boarding Pass Body -->
        <div class="p-6 grid lg:grid-cols-12 gap-6 items-start">
          <div class="lg:col-span-8 space-y-6">
            <div class="grid sm:grid-cols-3 gap-5 pb-6 border-b border-dashed border-[#DFDBD2]">
              <div>
                <div class="text-[11px] font-mono uppercase text-[#445B55] flex items-center gap-1">
                  <MapPin class="w-3.5 h-3.5 text-[#C8832B]" /> Pool Keberangkatan
                </div>
                <div class="text-xl font-bold text-[#0C2922] mt-1">{booking.origin_city}</div>
                <div class="text-xs text-[#445B55]">{booking.origin_pool_name}</div>
                <div class="font-mono text-sm font-bold text-[#C8832B] mt-1.5 flex items-center gap-1">
                  <Clock class="w-3.5 h-3.5" /> {booking.departure_time} WIB ({booking.boarding_gate || 'Peron 1'})
                </div>
              </div>

              <div>
                <div class="text-[11px] font-mono uppercase text-[#445B55] flex items-center gap-1">
                  <MapPin class="w-3.5 h-3.5 text-[#0C2922]" /> Pool Tujuan
                </div>
                <div class="text-xl font-bold text-[#0C2922] mt-1">{booking.destination_city}</div>
                <div class="text-xs text-[#445B55]">{booking.destination_pool_name}</div>
                <div class="font-mono text-xs text-[#445B55] mt-1.5">
                  Estimasi tiba {booking.arrival_time} WIB
                </div>
              </div>

              <div>
                <div class="text-[11px] font-mono uppercase text-[#445B55] flex items-center gap-1">
                  <Armchair class="w-3.5 h-3.5 text-[#C8832B]" /> Kursi &amp; Armada
                </div>
                <div class="text-xl font-bold font-mono text-[#0C2922] mt-1">Kursi {booking.seat_numbers}</div>
                <div class="text-xs text-[#445B55] flex items-center gap-1 mt-0.5">
                  <Bus class="w-3.5 h-3.5" />
                  {booking.vehicle_plate ? `Unit ${booking.vehicle_plate}` : 'Unit dialokasikan di pool'}
                </div>
                <div class="font-mono text-sm font-bold text-[#0C2922] mt-1.5 tabular-nums">
                  {formatIDR(booking.total_amount)}
                </div>
              </div>
            </div>

            <div>
              <h3 class="text-xs font-mono uppercase text-[#445B55] font-semibold mb-3">
                Daftar Penumpang Terdaftar ({seats.length} Kursi)
              </h3>
              <div class="grid sm:grid-cols-2 gap-2.5">
                {#each seats as seat}
                  <div class="rounded-xl border border-[#DFDBD2] bg-[#FAF8F4] px-4 py-3 flex items-center justify-between gap-3">
                    <div class="flex items-center gap-3">
                      <span class="px-2.5 py-1 rounded-lg bg-[#0C2922] text-white font-mono text-xs font-bold">
                        {seat.seat_number}
                      </span>
                      <div>
                        <div class="text-sm font-bold text-[#0C2922]">{seat.passenger_name}</div>
                        <div class="text-[11px] text-[#445B55]">{seat.passenger_phone || booking.passenger_phone}</div>
                      </div>
                    </div>
                    <span class="font-mono text-[10px] uppercase font-semibold text-[#C8832B]">{seat.status}</span>
                  </div>
                {/each}
              </div>
            </div>

            {#if booking.status !== 'cancelled' && booking.payment_status === 'unpaid'}
              <div class="rounded-2xl bg-amber-50/80 border border-amber-200 p-4 space-y-3 text-xs text-[#0C2922] no-print">
                <div class="font-bold text-amber-900">Tiket Belum Dibayar — Menunggu Pelunasan &amp; Konfirmasi Admin</div>
                {#if booking.payment_method === 'cash'}
                  <p class="text-amber-900/85">
                    Lakukan pembayaran tunai di loket pool keberangkatan sebesar <strong class="tabular-nums">{formatIDR(booking.total_amount)}</strong> dengan menunjukkan QR kode booking ini.
                  </p>
                {:else}
                  <p class="text-amber-900/85">
                    Bayar tepat sebesar <strong class="font-mono tabular-nums">{formatIDR(booking.total_amount)}</strong>
                    {#if company?.bank_account_number}
                      ke <strong>{company.bank_name}</strong> rek. <strong class="font-mono">{company.bank_account_number}</strong> a.n. {company.bank_account_holder}
                    {/if}
                    lalu kirim referensi transfer/QRIS Anda di bawah ini agar diverifikasi admin.
                  </p>
                  <form onsubmit={submitProof} class="pt-2 border-t border-amber-200/80 grid sm:grid-cols-12 gap-2.5 items-end">
                    <div class="sm:col-span-5">
                      <label for="tk-name" class="block text-[11px] font-semibold text-amber-900 mb-1">Nama Pengirim</label>
                      <input id="tk-name" type="text" required bind:value={proofSenderName} class="w-full px-3 py-2 rounded-xl border border-amber-300 bg-white text-xs" />
                    </div>
                    <div class="sm:col-span-4">
                      <label for="tk-ref" class="block text-[11px] font-semibold text-amber-900 mb-1">No. Referensi / Ref Transaksi</label>
                      <input id="tk-ref" type="text" required bind:value={proofReferenceNo} placeholder="Mis. TRF-88291" class="w-full px-3 py-2 rounded-xl border border-amber-300 bg-white text-xs font-mono" />
                    </div>
                    <div class="sm:col-span-3">
                      <button type="submit" disabled={confirmingProof} class="w-full px-3 py-2 rounded-xl bg-[#0C2922] text-white font-bold text-xs cursor-pointer">
                        {confirmingProof ? 'Mengirim…' : 'Konfirmasi Bayar'}
                      </button>
                    </div>
                  </form>
                  {#if proofErr}
                    <p class="text-xs text-rose-700 font-semibold">{proofErr}</p>
                  {/if}
                {/if}
              </div>
            {:else if booking.payment_status === 'pending_verification'}
              <div class="rounded-2xl bg-sky-50 border border-sky-200 p-4 text-xs text-sky-900 space-y-1 no-print">
                <div class="font-bold">Menunggu Verifikasi Pembayaran Admin</div>
                <p>Konfirmasi transaksi Anda telah diterima dan sedang diverifikasi oleh petugas pool/keuangan.</p>
                {#if proofMsg}<p class="font-semibold text-emerald-800">{proofMsg}</p>{/if}
              </div>
            {/if}
          </div>

          <div class="lg:col-span-4 rounded-2xl bg-[#FAF8F4] border border-[#DFDBD2] p-5 flex flex-col items-center text-center space-y-3">
            <TicketQrSvg
              value={`${typeof window !== 'undefined' ? window.location.origin : ''}/cek-tiket/${encodeURIComponent(booking.booking_code)}`}
              code={booking.booking_code}
            />
            <BarcodeSvg code={booking.booking_code} />
            <div class="text-xs font-semibold text-[#0C2922]">
              {booking.payment_status === 'paid' ? 'Siap Scan Check-In di Pool' : 'QR Referensi Reservasi'}
            </div>
            <p class="text-[11px] text-[#445B55]">
              Hadir di pool minimal 20 menit sebelum waktu keberangkatan.
            </p>
          </div>
        </div>
      </div>
    {/if}
  </div>
</div>
