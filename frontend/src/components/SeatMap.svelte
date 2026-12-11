<script lang="ts">
  import { Check, Lock, DoorOpen, Disc, Wifi, Zap } from '@lucide/svelte';
  import type { BookingSeat } from '../lib/api';

  interface SeatLayout {
    cols: number;
    rows: string[][];
  }

  let {
    seatLayoutJson,
    occupiedSeats = [],
    selectedSeats = [],
    seatDetails = {},
    onToggle,
    onSeatInspect,
    readonly = false,
    compact = false,
  }: {
    seatLayoutJson: string;
    occupiedSeats?: string[];
    selectedSeats?: string[];
    seatDetails?: Record<string, BookingSeat>;
    onToggle?: (seat: string) => void;
    onSeatInspect?: (seatCode: string, detail?: BookingSeat) => void;
    readonly?: boolean;
    compact?: boolean;
  } = $props();

  const layout = $derived.by<SeatLayout>(() => {
    try {
      const parsed = JSON.parse(seatLayoutJson || '{}');
      if (Array.isArray(parsed.rows)) {
        return { cols: Number(parsed.cols) || 3, rows: parsed.rows };
      }
    } catch {
      // fallback default
    }
    return {
      cols: 3,
      rows: [
        ['DRIVER', '', '1A'],
        ['2A', '', '2B'],
        ['3A', '', '3B'],
        ['4A', '4B', '4C'],
      ],
    };
  });

  const occupiedSet = $derived(new Set(occupiedSeats.map((s) => s.toUpperCase())));
  const selectedSet = $derived(new Set(selectedSeats.map((s) => s.toUpperCase())));

  function handleSeatClick(cell: string) {
    const code = cell.toUpperCase();
    const isOccupied = occupiedSet.has(code);
    if (onSeatInspect) {
      onSeatInspect(code, seatDetails[code]);
      return;
    }
    if (readonly || !onToggle || isOccupied) return;
    onToggle(code);
  }
</script>

{#if compact}
  <!-- Compact Visual Cabin Layout Preview -->
  <div class="rounded-xl border border-current/15 bg-black/5 px-3 py-3">
    <div class="mx-auto max-w-[144px]">
      <div class="mx-4 h-2 rounded-t-full border-x border-t border-current/25"></div>
      <div class="rounded-b-xl rounded-t-md border border-current/20 p-2 grid gap-1.5">
        {#each layout.rows as row}
          <div
            class="grid gap-1.5"
            style={`grid-template-columns: repeat(${layout.cols || row.length}, minmax(0, 1fr));`}
          >
            {#each row as cell}
              {@const code = (cell || '').trim().toUpperCase()}
              {#if code === '' || code === 'AISLE'}
                <div class="h-5"></div>
              {:else if code === 'DRIVER'}
                <div class="h-5 rounded bg-current/15 flex items-center justify-center">
                  <Disc class="w-3 h-3 opacity-70" />
                </div>
              {:else}
                <div class="h-5 rounded-md border border-current/30 bg-current/10 flex items-center justify-center font-mono text-[9px] font-bold">
                  {code}
                </div>
              {/if}
            {/each}
          </div>
        {/each}
      </div>
    </div>
  </div>
{:else}
  <div class="rounded-2xl border border-[#DFDBD2] bg-white p-4 sm:p-5 shadow-xs">
    <!-- Compact Visual Legend -->
    <div class="flex items-center justify-between gap-2 pb-3.5 border-b border-[#EFECE5]">
      <span class="text-xs font-bold text-[#0C2922] uppercase tracking-wider font-mono">
        Posisi Kursi
      </span>
      <div class="flex items-center gap-3 text-[11px] font-semibold">
        <span class="inline-flex items-center gap-1.5 text-[#0C2922]">
          <span class="w-3 h-3 rounded bg-white border-2 border-[#0C2922]/30"></span>
          Kosong
        </span>
        <span class="inline-flex items-center gap-1.5 text-[#C8832B]">
          <span class="w-3 h-3 rounded bg-[#C8832B]"></span>
          Dipilih
        </span>
        <span class="inline-flex items-center gap-1.5 text-slate-400">
          <span class="w-3 h-3 rounded bg-slate-200"></span>
          Terisi
        </span>
      </div>
    </div>

    <!-- Realistic Vehicle Top-Down Chassis -->
    <div class="mt-4 mx-auto max-w-[292px] relative">
      <!-- Side Mirrors -->
      <div class="hidden sm:block absolute -left-2.5 top-9 w-2.5 h-5 rounded-l-md bg-[#0C2922]/30"></div>
      <div class="hidden sm:block absolute -right-2.5 top-9 w-2.5 h-5 rounded-r-md bg-[#0C2922]/30"></div>

      <!-- Front Hood & Headlights -->
      <div class="relative mx-3 h-7 rounded-t-[32px] border-x-2 border-t-2 border-[#0C2922]/25 bg-gradient-to-b from-[#0C2922]/12 to-transparent flex items-center justify-between px-4">
        <span class="w-3 h-1.5 rounded-full bg-[#E5A93C]"></span>
        <span class="text-[9px] font-mono uppercase tracking-widest text-[#445B55] font-bold">Depan</span>
        <span class="w-3 h-1.5 rounded-full bg-[#E5A93C]"></span>
      </div>

      <!-- Cabin Shell -->
      <div class="rounded-b-[26px] rounded-t-xl border-2 border-[#0C2922]/25 bg-[#FAF8F4] px-3.5 pt-3 pb-4 shadow-inner">
        <!-- Entry Door & Cabin Icons -->
        <div class="mb-3 flex items-center justify-between text-[10px] font-mono text-[#445B55]">
          <div class="flex items-center gap-1.5">
            <Wifi class="w-3 h-3 text-[#0C2922]/60" />
            <Zap class="w-3 h-3 text-[#C8832B]" />
          </div>
          <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-emerald-50 border border-emerald-200 text-emerald-800 font-semibold">
            <DoorOpen class="w-3 h-3" /> Pintu
          </span>
        </div>

        <div class="grid gap-2.5">
          {#each layout.rows as row, rowIdx}
            <div
              class="grid gap-2.5 items-center"
              style={`grid-template-columns: repeat(${layout.cols || row.length}, minmax(0, 1fr));`}
            >
              {#each row as cell}
                {@const code = (cell || '').trim().toUpperCase()}
                {#if code === '' || code === 'AISLE'}
                  <div class="h-14 flex items-center justify-center" aria-hidden="true">
                    {#if rowIdx > 0}
                      <span class="w-1 h-4 rounded-full bg-[#DFDBD2]/80"></span>
                    {/if}
                  </div>
                {:else if code === 'DRIVER'}
                  <div
                    class="h-14 rounded-xl border border-[#DFDBD2] bg-[#EFECE5] flex flex-col items-center justify-center text-[#0C2922]"
                    title="Pengemudi"
                  >
                    <Disc class="w-5 h-5" />
                    <span class="text-[9px] font-mono font-bold uppercase mt-0.5 opacity-70">Sopir</span>
                  </div>
                {:else}
                  {@const isOccupied = occupiedSet.has(code)}
                  {@const isSelected = selectedSet.has(code)}
                  {@const detail = seatDetails[code]}

                  <button
                    type="button"
                    disabled={!onSeatInspect && (readonly || isOccupied)}
                    onclick={() => handleSeatClick(code)}
                    title={detail ? `${code}: ${detail.passenger_name}` : `Kursi ${code}`}
                    aria-label={`Kursi ${code}${isOccupied ? ' terisi' : isSelected ? ' dipilih' : ' tersedia'}`}
                    aria-pressed={isSelected}
                    class="group relative h-14 rounded-xl border-2 transition-all flex flex-col items-center justify-center overflow-hidden {isSelected
                      ? 'bg-[#C8832B] border-[#A6691B] text-white shadow-md scale-[1.03] cursor-pointer'
                      : isOccupied
                        ? onSeatInspect
                          ? 'bg-[#0C2922] border-[#0C2922] text-white hover:bg-[#163B32] cursor-pointer'
                          : 'bg-slate-200/85 border-slate-300 text-slate-400 cursor-not-allowed'
                        : 'bg-white border-[#0C2922]/25 text-[#0C2922] hover:border-[#C8832B] hover:bg-[#C8832B]/5 cursor-pointer shadow-2xs'}"
                  >
                    <!-- Seat Headrest -->
                    <span
                      class="absolute top-0 inset-x-2 h-1.5 rounded-b-sm {isSelected
                        ? 'bg-white/45'
                        : isOccupied
                          ? 'bg-white/20'
                          : 'bg-[#0C2922]/15 group-hover:bg-[#C8832B]/45'}"
                    ></span>
                    <!-- Armrests -->
                    <span class="absolute left-0 inset-y-2.5 w-1 rounded-r {isSelected ? 'bg-white/30' : 'bg-[#0C2922]/10'}"></span>
                    <span class="absolute right-0 inset-y-2.5 w-1 rounded-l {isSelected ? 'bg-white/30' : 'bg-[#0C2922]/10'}"></span>

                    <div class="flex items-center gap-1 mt-1">
                      {#if isSelected}
                        <Check class="w-3.5 h-3.5 stroke-[2.5]" />
                      {:else if isOccupied && !detail}
                        <Lock class="w-3 h-3" />
                      {/if}
                      <span class="font-mono text-xs font-bold tabular-nums">{code}</span>
                    </div>

                    {#if detail}
                      <span class="text-[9px] truncate max-w-[90%] px-1 opacity-90">
                        {detail.passenger_name.split(' ')[0]}
                      </span>
                    {/if}
                  </button>
                {/if}
              {/each}
            </div>
          {/each}
        </div>
      </div>
    </div>
  </div>
{/if}
