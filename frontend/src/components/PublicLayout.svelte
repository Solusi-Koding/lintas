<script lang="ts">
  import type { Snippet } from 'svelte';
  import {
    Bus,
    Ticket,
    QrCode,
    ShieldCheck,
    Menu,
    X,
    Phone,
    Mail,
    MapPin,
    ArrowUpRight,
    Clock,
  } from '@lucide/svelte';
  import { navigate, router } from '../lib/router.svelte';
  import type { CompanySetting } from '../lib/api';
  import BrandLogo from './BrandLogo.svelte';

  let {
    company = null,
    demo = false,
    children,
  }: {
    company?: CompanySetting | null;
    demo?: boolean;
    children: Snippet;
  } = $props();
  let mobileOpen = $state(false);

  const navItems = [
    { href: '/', label: 'Beranda' },
    { href: '/pesan', label: 'Jadwal & Pesan Tiket' },
    { href: '/cek-tiket', label: 'Cek E-Ticket' },
  ];

  const popularCorridors = [
    { label: 'Jakarta → Bandung', code: 'JKT–BDG' },
    { label: 'Jakarta → Semarang', code: 'JKT–SMG' },
    { label: 'Bandung → Yogyakarta', code: 'BDG–YOG' },
    { label: 'Semarang → Surabaya', code: 'SMG–SBY' },
  ];

  const waHref = $derived.by(() => {
    const raw = (company?.whatsapp || '081288994400').replace(/[^0-9]/g, '');
    const intl = raw.startsWith('0') ? `62${raw.slice(1)}` : raw;
    return `https://wa.me/${intl}`;
  });

  function go(e: Event, href: string) {
    e.preventDefault();
    mobileOpen = false;
    navigate(href);
  }
</script>

<div class="min-h-screen flex flex-col bg-[#FAF8F4] text-[#0C2922]">
  {#if demo}
    <div class="bg-[#0C2922] text-[#F4D08A] text-center text-[11px] sm:text-xs font-semibold px-4 py-1.5 border-b border-white/10 no-print">
      Mode Demo — Data direset otomatis setiap pukul 00:00 WIB. Jangan unggah dokumen atau data asli.
    </div>
  {/if}
  <!-- Warm Linen Hospitality Utility Bar (Desktop/Tablet only so mobile stays clean) -->
  <div class="hidden sm:block bg-[#F3EFE6] text-[#0C2922] text-[11px] border-b border-[#E5DFD2] no-print">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 h-8 flex items-center justify-between gap-4">
      <div class="flex items-center gap-2.5 truncate">
        <span class="inline-flex items-center gap-1.5 font-mono uppercase tracking-[0.1em] text-[#0C2922] font-semibold shrink-0">
          <span class="w-1.5 h-1.5 rounded-full bg-emerald-600"></span>
          Operasional Setiap Hari
        </span>
        <span class="text-[#0C2922]/25 hidden sm:inline">&bull;</span>
        <span class="truncate text-[#445B55] hidden sm:inline">
          Shuttle Eksekutif Antar-Kota Pulau Jawa
        </span>
      </div>

      <div class="flex items-center gap-5 shrink-0">
        <span class="hidden md:inline-flex items-center gap-1.5 text-[#445B55]">
          <Clock class="w-3 h-3 text-[#C8832B]" />
          05.30–21.30 WIB
        </span>
        <a
          href={waHref}
          target="_blank"
          rel="noopener noreferrer"
          class="inline-flex items-center gap-1 font-mono font-semibold text-[#0C2922] hover:text-[#C8832B] transition-colors"
        >
          <span>Reservasi WA: {company?.whatsapp || '0812-8899-4400'}</span>
          <ArrowUpRight class="w-3 h-3 text-[#C8832B]" />
        </a>
      </div>
    </div>
  </div>

  <!-- Crisp Sticky Header with Pill Navigation -->
  <header class="sticky top-0 z-40 border-b border-[#E5DFD2] bg-white/95 backdrop-blur-md no-print">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 h-16 flex items-center justify-between gap-6">
      <a
        href="/"
        onclick={(e) => go(e, '/')}
        class="flex items-center gap-3 group shrink-0"
      >
        <BrandLogo size={40} logoUrl={company?.logo_url || ''} />
        <div>
          <div class="text-[15px] font-bold tracking-tight text-[#0C2922] leading-none font-display">
            {company?.company_name || 'Lintas Eksekutif'}
          </div>
          <div class="text-[10px] font-mono uppercase tracking-[0.14em] text-[#445B55] mt-1">
            Trans-Java Executive Shuttle
          </div>
        </div>
      </a>

      <nav class="hidden md:flex items-center gap-1.5 bg-[#FAF8F4] border border-[#E5DFD2] rounded-full p-1" aria-label="Navigasi utama">
        {#each navItems as item}
          {@const active = router.path === item.href || (item.href !== '/' && router.path.startsWith(item.href))}
          <a
            href={item.href}
            onclick={(e) => go(e, item.href)}
            class="px-4 py-1.5 rounded-full text-xs font-semibold transition-all {active
              ? 'bg-[#0C2922] text-white shadow-2xs'
              : 'text-[#445B55] hover:text-[#0C2922]'}"
          >
            {item.label}
          </a>
        {/each}
      </nav>

      <div class="hidden md:flex items-center gap-2.5 shrink-0">
        <a
          href="/cek-tiket"
          onclick={(e) => go(e, '/cek-tiket')}
          class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-full text-xs font-semibold text-[#0C2922] border border-[#DFDBD2] hover:border-[#0C2922] bg-white transition-colors"
        >
          <QrCode class="w-3.5 h-3.5 text-[#C8832B]" />
          Cek E-Ticket
        </a>
        <a
          href="/pesan"
          onclick={(e) => go(e, '/pesan')}
          class="inline-flex items-center gap-1.5 px-4 py-2 rounded-full text-xs font-bold bg-[#C8832B] text-white hover:bg-[#A6691B] active:scale-[0.99] transition-all shadow-xs"
        >
          <Ticket class="w-3.5 h-3.5" />
          Pesan Kursi
        </a>
      </div>

      <button
        type="button"
        class="md:hidden p-2 rounded-xl text-[#0C2922] hover:bg-[#FAF8F4] transition-colors cursor-pointer"
        onclick={() => (mobileOpen = !mobileOpen)}
        aria-label="Menu"
      >
        {#if mobileOpen}
          <X class="w-5 h-5" />
        {:else}
          <Menu class="w-5 h-5" />
        {/if}
      </button>
    </div>

    {#if mobileOpen}
      <div class="md:hidden border-t border-[#E5DFD2] bg-white px-4 py-4 space-y-1.5 shadow-lg">
        {#each navItems as item}
          {@const active = router.path === item.href || (item.href !== '/' && router.path.startsWith(item.href))}
          <a
            href={item.href}
            onclick={(e) => go(e, item.href)}
            class="flex items-center justify-between px-4 py-2.5 rounded-full text-sm font-semibold {active
              ? 'bg-[#0C2922] text-white'
              : 'text-[#0C2922] hover:bg-[#FAF8F4]'}"
          >
            <span>{item.label}</span>
          </a>
        {/each}
        <div class="pt-2 border-t border-[#EFECE5] grid grid-cols-2 gap-2">
          <a
            href="/pesan"
            onclick={(e) => go(e, '/pesan')}
            class="px-3 py-2.5 rounded-full text-xs font-bold bg-[#C8832B] text-white text-center"
          >
            Pesan Kursi
          </a>
          <a
            href="/admin"
            onclick={(e) => go(e, '/admin')}
            class="px-3 py-2.5 rounded-full text-xs font-semibold border border-[#DFDBD2] text-[#0C2922] text-center"
          >
            Portal Staf
          </a>
        </div>
      </div>
    {/if}
  </header>

  <main class="flex-1">
    {@render children()}
  </main>

  <footer class="bg-[#0A201B] text-emerald-100/80 border-t border-white/10 no-print">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-14 grid grid-cols-1 md:grid-cols-12 gap-10">
      <div class="md:col-span-4 space-y-4">
        <div class="flex items-center gap-3">
          <BrandLogo size={40} logoUrl={company?.logo_url || ''} />
          <div>
            <span class="text-lg font-bold text-white font-display block leading-tight">
              {company?.company_name || 'Lintas Eksekutif'}
            </span>
            <span class="text-[10px] font-mono uppercase tracking-[0.14em] text-emerald-200/60">
              Shuttle &amp; Executive Travel
            </span>
          </div>
        </div>
        <p class="text-sm text-emerald-100/70 leading-relaxed max-w-sm">
          {company?.description || 'Operator shuttle eksekutif antar-kota di Pulau Jawa dengan jadwal pasti, kabin nyaman, dan e-ticket QR tanpa antre.'}
        </p>
      </div>

      <div class="md:col-span-2">
        <h3 class="text-[11px] font-mono font-semibold text-[#E5A93C] uppercase tracking-[0.14em] mb-4">
          Navigasi
        </h3>
        <ul class="space-y-2.5 text-sm">
          <li>
            <a href="/" onclick={(e) => go(e, '/')} class="hover:text-white transition-colors">
              Beranda &amp; Rute
            </a>
          </li>
          <li>
            <a href="/pesan" onclick={(e) => go(e, '/pesan')} class="hover:text-white transition-colors inline-flex items-center gap-1.5">
              <Ticket class="w-3.5 h-3.5 text-[#E5A93C]" /> Pesan Tiket
            </a>
          </li>
          <li>
            <a href="/cek-tiket" onclick={(e) => go(e, '/cek-tiket')} class="hover:text-white transition-colors inline-flex items-center gap-1.5">
              <QrCode class="w-3.5 h-3.5 text-[#E5A93C]" /> Cek E-Ticket
            </a>
          </li>
          <li>
            <a href="/admin" onclick={(e) => go(e, '/admin')} class="hover:text-white transition-colors text-emerald-200/60">
              Portal Staf
            </a>
          </li>
        </ul>
      </div>

      <div class="md:col-span-3">
        <h3 class="text-[11px] font-mono font-semibold text-[#E5A93C] uppercase tracking-[0.14em] mb-4">
          Koridor Populer
        </h3>
        <ul class="space-y-2.5 text-sm">
          {#each popularCorridors as c}
            <li>
              <a
                href="/pesan"
                onclick={(e) => go(e, '/pesan')}
                class="group inline-flex items-center gap-2 text-emerald-50 hover:text-[#E5A93C] transition-colors"
              >
                <span class="font-mono text-[10px] px-2 py-0.5 rounded-full bg-white/5 border border-white/10 text-emerald-200/75 group-hover:border-[#E5A93C]/50 group-hover:text-[#E5A93C]">
                  {c.code}
                </span>
                <span>{c.label}</span>
              </a>
            </li>
          {/each}
        </ul>
      </div>

      <div class="md:col-span-3">
        <h3 class="text-[11px] font-mono font-semibold text-[#E5A93C] uppercase tracking-[0.14em] mb-4">
          Pool Pusat
        </h3>
        <ul class="space-y-3 text-sm text-emerald-100/70">
          <li class="flex items-start gap-2.5">
            <MapPin class="w-4 h-4 text-[#E5A93C] shrink-0 mt-0.5" />
            <span>{company?.address || 'Jl. HR Rasuna Said Kav. B-12, Jakarta Selatan'}</span>
          </li>
          <li class="flex items-center gap-2.5">
            <Phone class="w-4 h-4 text-[#E5A93C] shrink-0" />
            <span>{company?.phone || '(021) 5099-4400'}</span>
          </li>
          <li class="flex items-center gap-2.5">
            <Mail class="w-4 h-4 text-[#E5A93C] shrink-0" />
            <span>{company?.email || 'halo@lintastravel.id'}</span>
          </li>
        </ul>
      </div>
    </div>

    <div class="border-t border-white/10">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-5 flex flex-col sm:flex-row items-center justify-between gap-2 text-xs text-emerald-200/50">
        <span>
          &copy; {new Date().getFullYear()} {company?.company_name || 'PT Lintas Perjalanan Nusantara'}.
        </span>
        <span class="font-mono text-[10px] uppercase tracking-[0.14em]">
          LINTAS EKSEKUTIF &bull; SHUTTLE ANTAR-KOTA JAWA
        </span>
      </div>
    </div>
  </footer>
</div>
