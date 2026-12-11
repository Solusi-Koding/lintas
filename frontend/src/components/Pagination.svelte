<script lang="ts">
  import type { PageMeta } from '../lib/api';

  let {
    meta,
    onPageChange,
  }: {
    meta: PageMeta;
    onPageChange: (page: number) => void;
  } = $props();
</script>

{#if meta.last_page > 1}
  <div class="mt-5 flex flex-wrap items-center justify-between gap-3 border-t border-black/8 pt-4 text-xs text-black/55">
    <span class="font-medium tabular-nums">
      Halaman {meta.page} dari {meta.last_page} ({meta.total} data)
    </span>
    <div class="flex items-center gap-2">
      <button
        type="button"
        disabled={meta.page <= 1}
        onclick={() => onPageChange(meta.page - 1)}
        class="rounded-xl border border-black/12 bg-white px-3.5 py-1.5 font-semibold text-[#0F2A24] transition-colors hover:bg-black/5 disabled:cursor-not-allowed disabled:opacity-40 cursor-pointer"
      >
        Sebelumnya
      </button>
      <button
        type="button"
        disabled={meta.page >= meta.last_page}
        onclick={() => onPageChange(meta.page + 1)}
        class="rounded-xl border border-black/12 bg-white px-3.5 py-1.5 font-semibold text-[#0F2A24] transition-colors hover:bg-black/5 disabled:cursor-not-allowed disabled:opacity-40 cursor-pointer"
      >
        Berikutnya
      </button>
    </div>
  </div>
{/if}
