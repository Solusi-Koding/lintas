<script lang="ts">
  import { formatIDR } from '../lib/format';

  interface CashflowPoint {
    date: string;
    cash_in: number;
    cash_out: number;
    net: number;
  }

  let { data = [] }: { data: CashflowPoint[] } = $props();

  const maxVal = $derived.by(() => {
    let m = 1;
    for (const pt of data) {
      m = Math.max(m, pt.cash_in, pt.cash_out);
    }
    return m;
  });
</script>

{#if data.length === 0}
  <div class="rounded-xl border border-dashed border-black/12 py-10 text-center text-sm text-black/45">
    Belum ada transaksi arus kas pada periode ini.
  </div>
{:else}
  <div class="space-y-4">
    <div class="flex items-center gap-5 text-xs font-medium text-black/60">
      <span class="inline-flex items-center gap-2">
        <span class="inline-block h-2.5 w-2.5 rounded-sm bg-[#D96B27]"></span>
        Kas masuk
      </span>
      <span class="inline-flex items-center gap-2">
        <span class="inline-block h-2.5 w-2.5 rounded-sm bg-[#0F2A24]"></span>
        Biaya keluar
      </span>
    </div>

    <div class="grid grid-flow-col auto-cols-fr items-end gap-2 h-44 border-b border-black/10 pb-2 pt-4">
      {#each data.slice(-14) as pt}
        {@const inH = Math.max(6, Math.round((pt.cash_in / maxVal) * 100))}
        {@const outH = Math.max(6, Math.round((pt.cash_out / maxVal) * 100))}
        <div
          class="group relative flex h-full flex-col items-center justify-end gap-1.5"
          title={`${pt.date}: Masuk ${formatIDR(pt.cash_in)} | Keluar ${formatIDR(pt.cash_out)}`}
        >
          <div class="flex h-32 w-full items-end justify-center gap-1">
            <div class="w-2.5 rounded-t bg-[#D96B27] transition-all group-hover:opacity-85" style={`height: ${inH}%`}></div>
            <div class="w-2.5 rounded-t bg-[#0F2A24] transition-all group-hover:opacity-85" style={`height: ${outH}%`}></div>
          </div>
          <span class="font-mono text-[10px] text-black/45 tabular-nums">
            {pt.date.slice(5)}
          </span>
        </div>
      {/each}
    </div>
  </div>
{/if}
