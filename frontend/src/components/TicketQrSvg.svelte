<script lang="ts">
  import QRCode from 'qrcode';

  let {
    value = '',
    code = '',
    sizeClass = 'h-32 w-32',
  }: {
    value?: string;
    code?: string;
    sizeClass?: string;
  } = $props();

  const payload = $derived((value || code || 'LNT').trim());

  const qrSvg = $derived.by(() => {
    const qr = QRCode.create(payload, { errorCorrectionLevel: 'M' });
    const size = qr.modules.size;
    const quiet = 3;
    const parts: string[] = [];

    for (let r = 0; r < size; r++) {
      let runStart = -1;
      for (let c = 0; c <= size; c++) {
        const filled = c < size && qr.modules.get(r, c) === 1;
        if (filled && runStart === -1) {
          runStart = c;
        } else if (!filled && runStart !== -1) {
          const w = c - runStart;
          parts.push(`M${runStart + quiet},${r + quiet}h${w}v1h-${w}z`);
          runStart = -1;
        }
      }
    }

    return {
      viewSize: size + quiet * 2,
      pathD: parts.join(''),
    };
  });
</script>

<svg
  viewBox="0 0 {qrSvg.viewSize} {qrSvg.viewSize}"
  shape-rendering="crispEdges"
  class="{sizeClass} rounded-xl border border-[#DFDBD2] bg-white shadow-2xs"
  role="img"
  aria-label={`QR Code verifikasi ${code || payload}`}
>
  <rect width={qrSvg.viewSize} height={qrSvg.viewSize} fill="#FFFFFF" />
  <path d={qrSvg.pathD} fill="#0C2922" />
</svg>
