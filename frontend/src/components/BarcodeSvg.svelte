<script lang="ts">
  import JsBarcode from 'jsbarcode';

  let {
    code = 'LNT-0001',
    height = 42,
    showText = true,
  }: {
    code?: string;
    height?: number;
    showText?: boolean;
  } = $props();

  const barcodeData = $derived.by(() => {
    const text = (code || 'LNT-0001').trim().toUpperCase();
    const out: { encodings?: { data?: string }[] } = {};
    try {
      JsBarcode(out as unknown as SVGElement, text, {
        format: 'CODE128',
        valid: () => {},
      });
    } catch {
      return { width: 100, pathD: '', text };
    }

    const bits = out.encodings?.[0]?.data || '';
    const quiet = 10;
    const parts: string[] = [];
    let runStart = -1;

    for (let i = 0; i <= bits.length; i++) {
      const bar = i < bits.length && bits[i] === '1';
      if (bar && runStart === -1) {
        runStart = i;
      } else if (!bar && runStart !== -1) {
        const w = i - runStart;
        parts.push(`M${runStart + quiet},4h${w}v${height}h-${w}z`);
        runStart = -1;
      }
    }

    return {
      width: bits.length + quiet * 2,
      pathD: parts.join(''),
      text,
    };
  });
</script>

<div class="inline-flex flex-col items-center rounded-lg border border-[#E5DFD2] bg-white px-2.5 py-1.5">
  <svg
    viewBox="0 0 {barcodeData.width} {height + 8}"
    shape-rendering="crispEdges"
    class="h-10 w-auto max-w-full"
    role="img"
    aria-label={`Barcode Code 128 ${barcodeData.text}`}
  >
    <rect width={barcodeData.width} height={height + 8} fill="#FFFFFF" />
    <path d={barcodeData.pathD} fill="#0C2922" />
  </svg>
  {#if showText}
    <span class="mt-0.5 font-mono text-[10px] font-bold tracking-[0.18em] text-[#0C2922]">
      {barcodeData.text}
    </span>
  {/if}
</div>
