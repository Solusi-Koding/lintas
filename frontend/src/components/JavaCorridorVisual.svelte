<script lang="ts">
  import { MapPin, ArrowRight, Bus } from '@lucide/svelte';
  import type { Pool } from '../lib/api';
  import { todayISO } from '../lib/format';
  import { navigate } from '../lib/router.svelte';
  import {
    POOL_COORDS,
    IDN_PATH,
    NEIGHBOR_PATH,
    ROUTE_JAVA_NORTH,
    ROUTE_SMG_YOG,
    CORRIDOR_JKT_BDG,
    CORRIDOR_BDG_YOG,
  } from '../lib/javaMapData';

  let { pools = [] }: { pools: Pool[] } = $props();

  interface PoolNode {
    code: keyof typeof POOL_COORDS;
    city: string;
    dx: number;
    dy: number;
    anchor: 'start' | 'middle' | 'end';
    frequency: string;
  }

  const nodes: PoolNode[] = [
    { code: 'JKT-KNG', city: 'Jakarta', dx: -4, dy: -5, anchor: 'end', frequency: 'Tiap 2 jam (06.00–21.00)' },
    { code: 'JKT-BKS', city: 'Bekasi', dx: 4, dy: -4, anchor: 'start', frequency: 'Pagi, siang & sore' },
    { code: 'BDG-PST', city: 'Bandung', dx: -3, dy: 9, anchor: 'end', frequency: 'Tiap jam ke Jakarta' },
    { code: 'SMG-PND', city: 'Semarang', dx: 0, dy: -6, anchor: 'middle', frequency: 'Harian & Suite Malam' },
    { code: 'YOG-JMB', city: 'Yogyakarta', dx: 0, dy: 10, anchor: 'middle', frequency: 'Pagi & malam' },
    { code: 'SBY-WRU', city: 'Surabaya', dx: 5, dy: -4, anchor: 'start', frequency: 'Harian Tol Trans-Jawa' },
  ];

  let activeCode = $state<keyof typeof POOL_COORDS>('JKT-KNG');
  const activeNode = $derived(nodes.find((n) => n.code === activeCode) || nodes[0]);
  const activePool = $derived(pools.find((p) => p.code === activeCode));

  function bookFromCity() {
    const orig = pools.find((p) => p.code === activeCode);
    const dest = pools.find((p) => p.code !== activeCode);
    if (orig && dest) {
      navigate(`/pesan?origin_pool_id=${orig.id}&destination_pool_id=${dest.id}&date=${todayISO()}`);
    } else {
      navigate('/pesan');
    }
  }
</script>

<div class="grid lg:grid-cols-12 gap-8 items-center text-white">
  <!-- Left: Pool Selector -->
  <div class="lg:col-span-5 space-y-5">
    <div>
      <div class="inline-flex items-center gap-2 font-mono text-[11px] uppercase tracking-[0.14em] text-[#E5A93C] font-semibold">
        <span class="w-2 h-2 rounded-full bg-[#E5A93C]"></span>
        <span>Koridor Pulau Jawa</span>
      </div>
      <h2 class="text-3xl sm:text-4xl font-bold tracking-[-0.03em] text-white mt-2">
        {pools.length || 6} Pool Terhubung Tol
      </h2>
    </div>

    <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-2 gap-2">
      {#each nodes as node}
        {@const selected = node.code === activeCode}
        <button
          type="button"
          onclick={() => (activeCode = node.code)}
          class="text-left px-3.5 py-2.5 rounded-2xl border transition-all cursor-pointer flex items-center justify-between gap-2 {selected
            ? 'bg-[#E5A93C] border-[#E5A93C] text-[#0C2922] shadow-md'
            : 'bg-white/[0.04] border-white/10 text-emerald-50 hover:bg-white/[0.08]'}"
        >
          <div class="min-w-0">
            <div class="font-mono text-[10px] {selected ? 'text-[#0C2922]/75 font-semibold' : 'opacity-70'}">{node.code}</div>
            <div class="font-bold text-sm truncate">{node.city}</div>
          </div>
          <span class="w-2 h-2 rounded-full shrink-0 {selected ? 'bg-[#0C2922]' : 'bg-white/25'}"></span>
        </button>
      {/each}
    </div>

    <div class="rounded-2xl bg-white/[0.05] border border-white/12 p-4 space-y-3">
      <div class="flex items-center justify-between gap-2">
        <div class="flex items-center gap-2">
          <MapPin class="w-4 h-4 text-[#E5A93C] shrink-0" />
          <span class="font-bold text-sm text-white">
            {activePool?.name || `Pool ${activeNode.city}`}
          </span>
        </div>
        {#if activePool?.is_hub}
          <span class="px-2.5 py-0.5 rounded-full bg-emerald-400/15 text-emerald-300 font-mono text-[10px] font-bold uppercase">
            Hub Utama
          </span>
        {/if}
      </div>

      {#if activePool?.address}
        <div class="text-xs text-emerald-100/70">{activePool.address}</div>
      {/if}

      <div class="pt-2.5 border-t border-white/10 flex flex-wrap items-center justify-between gap-3">
        <div class="text-xs text-emerald-300 font-medium flex items-center gap-1.5">
          <Bus class="w-3.5 h-3.5" /> {activeNode.frequency}
        </div>
        <button
          type="button"
          onclick={bookFromCity}
          class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-full bg-white text-[#0C2922] hover:bg-[#E5A93C] text-xs font-bold cursor-pointer transition-colors"
        >
          <span>Jadwal {activeNode.city}</span>
          <ArrowRight class="w-3.5 h-3.5" />
        </button>
      </div>
    </div>
  </div>

  <!-- Right: Real Natural Earth 50m Java Coastline Map -->
  <div class="lg:col-span-7">
    <div class="rounded-2xl bg-[#071612] border border-white/12 p-3 sm:p-4 shadow-2xl">
      <div class="flex items-center justify-between px-2 pb-2.5 text-[11px] font-mono text-emerald-200/60">
        <span>CORRIDOR MAP // PULAU JAWA (TOL TRANS-JAWA)</span>
        <span class="text-[#E5A93C] font-semibold">POOL AKTIF: {activeCode}</span>
      </div>

      <svg
        viewBox="255 245 280 100"
        class="w-full h-auto select-none rounded-xl bg-[#04100D] border border-white/10"
      >
        <defs>
          <radialGradient id="javaOceanGlow" cx="50%" cy="55%" r="60%">
            <stop offset="0%" stop-color="#174438" stop-opacity="0.5" />
            <stop offset="100%" stop-color="#04100D" stop-opacity="0" />
          </radialGradient>
          <radialGradient id="javaPoolGlow" cx="50%" cy="50%" r="50%">
            <stop offset="0%" stop-color="#E5A93C" stop-opacity="0.7" />
            <stop offset="100%" stop-color="#E5A93C" stop-opacity="0" />
          </radialGradient>
          <path id="pathJavaNorth" d={ROUTE_JAVA_NORTH} />
          <path id="pathJktBdg" d={CORRIDOR_JKT_BDG} />
          <path id="pathBdgYog" d={CORRIDOR_BDG_YOG} />
          <path id="pathSmgYog" d={ROUTE_SMG_YOG} />
        </defs>

        <!-- Ocean Background & Geographic Graticules -->
        <rect x="255" y="245" width="280" height="100" fill="url(#javaOceanGlow)" />
        <g stroke="#0F2C24" stroke-width="0.35" stroke-dasharray="1 2">
          <line x1="295" y1="245" x2="295" y2="345" />
          <line x1="346" y1="245" x2="346" y2="345" />
          <line x1="397" y1="245" x2="397" y2="345" />
          <line x1="448" y1="245" x2="448" y2="345" />
          <line x1="499" y1="245" x2="499" y2="345" />
          <line x1="255" y1="272" x2="535" y2="272" />
          <line x1="255" y1="305" x2="535" y2="305" />
        </g>

        <!-- Real Natural Earth Coastlines -->
        <path d={NEIGHBOR_PATH} fill="#091D18" stroke="#18382F" stroke-width="0.4" />
        <path d={IDN_PATH} fill="#123229" stroke="#31705E" stroke-width="0.65" stroke-linejoin="round" />

        <g class="fill-emerald-200/45 text-[4px] font-mono" style="font-family: var(--font-mono)">
          <text x="297" y="252">106° BT</text>
          <text x="348" y="252">108° BT</text>
          <text x="399" y="252">110° BT</text>
          <text x="450" y="252">112° BT</text>
          <text x="501" y="252">114° BT</text>
          <text x="360" y="268">LAUT JAWA</text>
        </g>

        <!-- Base Toll Highways -->
        <use href="#pathJavaNorth" fill="none" stroke="#284B41" stroke-width="1.4" stroke-linecap="round" />
        <use href="#pathJktBdg" fill="none" stroke="#284B41" stroke-width="1.4" stroke-linecap="round" />
        <use href="#pathBdgYog" fill="none" stroke="#284B41" stroke-width="1.2" stroke-linecap="round" />
        <use href="#pathSmgYog" fill="none" stroke="#284B41" stroke-width="1.2" stroke-linecap="round" />

        <!-- Animated Active Corridors -->
        <use
          href="#pathJavaNorth"
          fill="none"
          stroke="#E5A93C"
          stroke-width="1.3"
          stroke-dasharray="3 4.5"
          stroke-linecap="round"
          class="animate-route-dash"
        />
        <use
          href="#pathJktBdg"
          fill="none"
          stroke="#6EE7B7"
          stroke-width="1.3"
          stroke-dasharray="2.5 4"
          stroke-linecap="round"
          class="animate-route-dash"
        />
        <use
          href="#pathBdgYog"
          fill="none"
          stroke="#34D399"
          stroke-width="1.05"
          stroke-dasharray="2.5 4"
          stroke-linecap="round"
          class="animate-route-dash"
        />
        <use
          href="#pathSmgYog"
          fill="none"
          stroke="#34D399"
          stroke-width="1.05"
          stroke-dasharray="2 3.5"
          stroke-linecap="round"
          class="animate-route-dash"
        />

        <!-- Moving Shuttle Dots -->
        <g>
          <circle r="2.2" fill="#E5A93C" opacity="0.4">
            <animateMotion dur="5.5s" repeatCount="indefinite" rotate="auto">
              <mpath href="#pathJavaNorth" />
            </animateMotion>
          </circle>
          <circle r="1.5" fill="#FFF" stroke="#E5A93C" stroke-width="0.7">
            <animateMotion dur="5.5s" repeatCount="indefinite" rotate="auto">
              <mpath href="#pathJavaNorth" />
            </animateMotion>
          </circle>
        </g>

        <g>
          <circle r="1.4" fill="#FFF" stroke="#34D399" stroke-width="0.7">
            <animateMotion dur="3.2s" repeatCount="indefinite" rotate="auto">
              <mpath href="#pathJktBdg" />
            </animateMotion>
          </circle>
        </g>

        <g>
          <circle r="1.3" fill="#34D399" stroke="#04100D" stroke-width="0.5">
            <animateMotion dur="4.2s" repeatCount="indefinite" rotate="auto">
              <mpath href="#pathBdgYog" />
            </animateMotion>
          </circle>
        </g>

        <!-- City Pool Pins -->
        {#each nodes as node}
          {@const [x, y] = POOL_COORDS[node.code]}
          {@const selected = node.code === activeCode}
          <g
            role="button"
            tabindex="0"
            onclick={() => (activeCode = node.code)}
            onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && (activeCode = node.code)}
            class="cursor-pointer"
          >
            {#if selected}
              <circle cx={x} cy={y} r="9" fill="url(#javaPoolGlow)" />
              <circle cx={x} cy={y} r="4.5" fill="none" stroke="#E5A93C" stroke-width="0.8" class="animate-pulse-ring" />
            {/if}
            <circle
              cx={x}
              cy={y}
              r={selected ? 2.8 : 2.1}
              fill={selected ? '#E5A93C' : '#FAF8F4'}
              stroke="#04100D"
              stroke-width="0.8"
            />
            <text
              x={x + node.dx}
              y={y + node.dy}
              text-anchor={node.anchor}
              class="text-[5.2px] font-bold {selected ? 'fill-[#E5A93C]' : 'fill-emerald-50'}"
              style="font-family: var(--font-sans); paint-order: stroke; stroke: #04100D; stroke-width: 1.6px;"
            >
              {node.city}
            </text>
          </g>
        {/each}
      </svg>
    </div>
  </div>
</div>
