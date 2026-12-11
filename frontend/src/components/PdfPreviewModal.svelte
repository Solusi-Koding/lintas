<script lang="ts">
  let {
    url = '',
    title = 'Pratinjau Dokumen PDF',
    onClose,
  }: {
    url: string;
    title?: string;
    onClose: () => void;
  } = $props();
</script>

{#if url}
  <div class="fixed inset-0 z-[400] flex items-center justify-center bg-black/60 p-4 backdrop-blur-sm">
    <div class="flex h-[88vh] w-full max-w-5xl flex-col overflow-hidden rounded-2xl border border-black/10 bg-[#FAF8F4] shadow-2xl">
      <div class="flex items-center justify-between border-b border-black/10 bg-white px-5 py-3.5">
        <h3 class="font-display text-lg font-bold text-[#0F2A24]">{title}</h3>
        <div class="flex items-center gap-2.5">
          <a
            href={url.includes('?') ? `${url}&download=1` : `${url}?download=1`}
            target="_blank"
            rel="noopener"
            class="rounded-xl bg-[#0F2A24] px-4 py-2 text-xs font-semibold text-white no-underline transition-colors hover:bg-[#19453B]"
          >
            Unduh PDF
          </a>
          <button
            type="button"
            onclick={onClose}
            class="rounded-xl border border-black/15 bg-white px-4 py-2 text-xs font-semibold text-[#0F2A24] transition-colors hover:bg-black/5 cursor-pointer"
          >
            Tutup
          </button>
        </div>
      </div>
      <iframe src={url} title={title} class="h-full w-full flex-1 bg-stone-200"></iframe>
    </div>
  </div>
{/if}
