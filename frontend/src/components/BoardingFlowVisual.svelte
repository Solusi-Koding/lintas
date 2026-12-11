<script lang="ts">
  import { CalendarSearch, ShieldCheck, QrCode, Bus } from '@lucide/svelte';

  const stages = [
    {
      num: '01',
      title: 'Pilih Jadwal & Kursi',
      desc: 'Tentukan rute, jam berangkat, dan klik langsung nomor kursi di denah kabin.',
      icon: CalendarSearch,
    },
    {
      num: '02',
      title: 'Kunci Reservasi',
      desc: 'Isi data penumpang untuk mengunci kursi sementara dan mendapatkan kode booking.',
      icon: QrCode,
    },
    {
      num: '03',
      title: 'Bayar & Verifikasi Admin',
      desc: 'Selesaikan via QRIS/transfer (kirim no. referensi) atau bayar langsung di loket pool.',
      icon: ShieldCheck,
    },
    {
      num: '04',
      title: 'Check-In & Berangkat',
      desc: 'Setelah lunas dikonfirmasi, tunjukkan QR e-ticket di lounge 20 menit sebelum berangkat.',
      icon: Bus,
    },
  ];
</script>

<div class="space-y-7" role="region" aria-label="Alur pemesanan hingga berangkat">
  <div class="flex flex-wrap items-end justify-between gap-4">
    <div>
      <span class="text-xs font-semibold text-[#C8832B]">Cara Memesan</span>
      <h2 class="text-2xl sm:text-3xl font-bold text-[#0C2922] tracking-[-0.025em] mt-1">
        4 Langkah Simpel Naik Shuttle
      </h2>
    </div>
    <p class="text-xs sm:text-sm text-[#445B55] max-w-md">
      Semua status kursi, pelunasan, hingga check-in terhubung langsung dengan petugas loket pool.
    </p>
  </div>

  <div class="grid sm:grid-cols-2 lg:grid-cols-4 gap-4">
    {#each stages as st}
      <div class="rounded-2xl border border-[#E5DFD2] bg-white p-5 sm:p-6 flex flex-col justify-between gap-4 shadow-2xs">
        <div class="flex items-center justify-between">
          <div class="w-10 h-10 rounded-full bg-[#ECF2EE] text-[#0C2922] flex items-center justify-center">
            <st.icon class="w-4 h-4" />
          </div>
          <span class="font-mono text-xs font-bold text-[#C8832B]">{st.num}</span>
        </div>
        <div>
          <h3 class="font-bold text-base text-[#0C2922]">{st.title}</h3>
          <p class="text-xs text-[#445B55] mt-1.5 leading-relaxed">{st.desc}</p>
        </div>
      </div>
    {/each}
  </div>
</div>
