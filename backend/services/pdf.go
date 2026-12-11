package services

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/boombuler/barcode/qr"
	"github.com/go-pdf/fpdf"
	"github.com/go-pdf/fpdf/contrib/barcode"

	"lintas/models"
)

func formatIDRPDF(n int64) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := fmt.Sprintf("%d", n)
	var out []byte
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, byte(c))
	}
	if neg {
		return "-Rp " + string(out)
	}
	return "Rp " + string(out)
}

func sanitizePDFText(s string) string {
	replacer := strings.NewReplacer(
		"\u2013", "-",
		"\u2014", "-",
		"\u2192", "->",
		"\u00d7", "x",
		"\u2022", "|",
		"\u2018", "'",
		"\u2019", "'",
		"\u201c", "\"",
		"\u201d", "\"",
		"\u00a0", " ",
		"\u2605", "*",
	)
	replaced := replacer.Replace(strings.TrimSpace(s))
	var b strings.Builder
	b.Grow(len(replaced))
	for _, r := range replaced {
		if r >= 32 && r <= 126 {
			b.WriteRune(r)
		} else if r == '\n' || r == '\r' || r == '\t' {
			b.WriteRune(' ')
		}
	}
	return strings.TrimSpace(b.String())
}

func safeStr(s, fallback string) string {
	s = sanitizePDFText(s)
	if s == "" {
		return sanitizePDFText(fallback)
	}
	return s
}

func truncateRunes(s string, max int) string {
	r := []rune(sanitizePDFText(s))
	if len(r) <= max {
		return string(r)
	}
	if max <= 3 {
		return string(r[:max])
	}
	return string(r[:max-3]) + "..."
}

func pdfBytes(pdf *fpdf.Fpdf) ([]byte, error) {
	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// drawBrandLogoPDF draws custom uploaded raster logo (if PNG/JPG/GIF) or Lintas Eksekutif's vector emblem when LogoInDocs is enabled.
func drawBrandLogoPDF(pdf *fpdf.Fpdf, company models.CompanySetting, x, y, size float64) float64 {
	if !company.LogoInDocs {
		return 0
	}

	if strings.HasPrefix(company.LogoURL, "/api/public/media/brand/") {
		filename := filepath.Base(company.LogoURL)
		ext := strings.ToLower(filepath.Ext(filename))
		imgType := ""
		switch ext {
		case ".png":
			imgType = "PNG"
		case ".jpg", ".jpeg":
			imgType = "JPG"
		case ".gif":
			imgType = "GIF"
		}
		if imgType != "" {
			if data, err := os.ReadFile(filepath.Join("storage", "uploads", "brand", filename)); err == nil {
				if _, _, cfgErr := image.DecodeConfig(bytes.NewReader(data)); cfgErr == nil {
					if pdf.GetImageInfo("brand_logo") == nil {
						pdf.RegisterImageOptionsReader("brand_logo", fpdf.ImageOptions{ImageType: imgType, ReadDpi: true}, bytes.NewReader(data))
					}
					if !pdf.Err() {
						pdf.SetFillColor(255, 255, 255)
						pdf.Rect(x, y, size, size, "F")
						pdf.ImageOptions("brand_logo", x+0.4, y+0.4, size-0.8, size-0.8, false, fpdf.ImageOptions{ImageType: imgType}, 0, "")
						return size + 3.2
					}
				}
			}
		}
	}

	// Default vector emblem: Editorial slate tile + Emerald forest accent + Double highway chevron
	pdf.SetFillColor(27, 107, 70)
	pdf.SetDrawColor(232, 168, 56)
	pdf.SetLineWidth(0.35)
	pdf.Rect(x, y, size, size, "DF")

	pdf.SetFillColor(248, 246, 241)
	pdf.Polygon([]fpdf.PointType{
		{X: x + size*0.20, Y: y + size*0.28},
		{X: x + size*0.50, Y: y + size*0.28},
		{X: x + size*0.72, Y: y + size*0.50},
		{X: x + size*0.50, Y: y + size*0.72},
		{X: x + size*0.20, Y: y + size*0.72},
		{X: x + size*0.42, Y: y + size*0.50},
	}, "F")

	pdf.SetFillColor(232, 168, 56)
	pdf.Circle(x+size*0.76, y+size*0.26, size*0.08, "F")

	return size + 3.2
}

// BuildBoardingPassPDF generates an A5 landscape e-ticket / boarding pass with QR code and Code128 barcode.
func BuildBoardingPassPDF(company models.CompanySetting, booking models.BookingDetail, seats []models.BookingSeat, baseURL string) ([]byte, error) {
	pdf := fpdf.New("L", "mm", "A5", "") // 210 x 148 mm
	pdf.SetMargins(10, 8, 10)
	pdf.SetAutoPageBreak(false, 8)
	pdf.AddPage()

	// Outer frame
	pdf.SetDrawColor(26, 29, 35)
	pdf.SetLineWidth(0.6)
	pdf.Rect(8, 8, 194, 132, "D")

	// Top editorial dark ink header
	pdf.SetFillColor(26, 29, 35)
	pdf.Rect(8, 8, 146, 16, "F")
	logoShift := drawBrandLogoPDF(pdf, company, 11.5, 10, 12)
	pdf.SetTextColor(248, 246, 241)
	pdf.SetFont("Helvetica", "B", 12)
	pdf.SetXY(13+logoShift, 10.5)
	pdf.CellFormat(136-logoShift, 5.5, strings.ToUpper(safeStr(company.CompanyName, "LINTAS EKSEKUTIF")), "", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 7.5)
	pdf.SetXY(13+logoShift, 16.5)
	pdf.CellFormat(136-logoShift, 4, "E-TICKET & BOARDING PASS  |  "+safeStr(company.Phone, "")+"  |  "+safeStr(company.Website, "lintastravel.id"), "", 0, "L", false, 0, "")

	// Fleet Class green badge on top-right
	pdf.SetFillColor(27, 107, 70)
	pdf.Rect(154, 8, 48, 16, "F")
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 13)
	pdf.SetXY(154, 10)
	pdf.CellFormat(48, 6.5, strings.ToUpper(safeStr(booking.FleetClassCode, "EXEC")), "", 0, "C", false, 0, "")
	pdf.SetFont("Helvetica", "", 7)
	pdf.SetXY(154, 16.5)
	pdf.CellFormat(48, 4.5, truncateRunes(safeStr(booking.FleetClassName, "Executive Shuttle"), 26), "", 0, "C", false, 0, "")

	// Route Matrix band
	pdf.SetFillColor(244, 241, 234)
	pdf.SetDrawColor(200, 196, 186)
	pdf.SetLineWidth(0.3)
	pdf.Rect(8, 24, 194, 28, "DF")

	// Origin
	pdf.SetTextColor(100, 105, 112)
	pdf.SetFont("Helvetica", "", 7)
	pdf.SetXY(13, 26.5)
	pdf.CellFormat(62, 4, "KEBERANGKATAN", "", 0, "L", false, 0, "")
	pdf.SetTextColor(26, 29, 35)
	pdf.SetFont("Helvetica", "B", 16)
	pdf.SetXY(13, 31)
	pdf.CellFormat(62, 7, strings.ToUpper(safeStr(booking.OriginPoolCode, "ORI")), "", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetXY(13, 39)
	pdf.CellFormat(66, 4.5, truncateRunes(booking.OriginPoolName, 34), "", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "B", 8)
	pdf.SetXY(13, 44.5)
	pdf.CellFormat(66, 4.5, booking.DepartureDate+"  |  "+booking.DepartureTime+" WIB", "", 0, "L", false, 0, "")

	// Arrow separator
	pdf.SetTextColor(27, 107, 70)
	pdf.SetFont("Helvetica", "B", 15)
	pdf.SetXY(76, 33)
	pdf.CellFormat(16, 7, "-->", "", 0, "C", false, 0, "")

	// Destination
	pdf.SetTextColor(100, 105, 112)
	pdf.SetFont("Helvetica", "", 7)
	pdf.SetXY(94, 26.5)
	pdf.CellFormat(60, 4, "TUJUAN", "", 0, "L", false, 0, "")
	pdf.SetTextColor(26, 29, 35)
	pdf.SetFont("Helvetica", "B", 16)
	pdf.SetXY(94, 31)
	pdf.CellFormat(60, 7, strings.ToUpper(safeStr(booking.DestinationPoolCode, "DST")), "", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetXY(94, 39)
	pdf.CellFormat(62, 4.5, truncateRunes(booking.DestinationPoolName, 34), "", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8)
	pdf.SetXY(94, 44.5)
	pdf.CellFormat(62, 4.5, "Est. Tiba "+safeStr(booking.ArrivalTime, "-")+" WIB  |  "+safeStr(booking.BoardingGate, "Peron 1"), "", 0, "L", false, 0, "")

	// Seat Hero Box on Right
	pdf.SetFillColor(26, 29, 35)
	pdf.Rect(158, 27, 39, 22, "F")
	pdf.SetTextColor(210, 214, 218)
	pdf.SetFont("Helvetica", "", 6.5)
	pdf.SetXY(158, 29)
	pdf.CellFormat(39, 4, "NOMOR KURSI", "", 0, "C", false, 0, "")
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 15)
	pdf.SetXY(158, 34.5)
	pdf.CellFormat(39, 8, truncateRunes(safeStr(booking.SeatNumbers, "-"), 12), "", 0, "C", false, 0, "")
	pdf.SetFont("Helvetica", "", 7)
	pdf.SetXY(158, 43.5)
	pdf.CellFormat(39, 4, fmt.Sprintf("%d Penumpang", booking.PassengerCount), "", 0, "C", false, 0, "")

	// Middle section: Passenger & Trip Details (left) + QR & Barcode (right)
	pdf.SetTextColor(100, 105, 112)
	pdf.SetFont("Helvetica", "", 7)
	pdf.SetXY(13, 56)
	pdf.CellFormat(75, 4, "PEMESAN / KONTAK UTAMA", "", 0, "L", false, 0, "")
	pdf.SetTextColor(26, 29, 35)
	pdf.SetFont("Helvetica", "B", 10.5)
	pdf.SetXY(13, 60.5)
	pdf.CellFormat(115, 5.5, truncateRunes(booking.PassengerName, 44), "", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetXY(13, 66)
	pdf.CellFormat(115, 4.5, "HP: "+booking.PassengerPhone+"   |   Jadwal: "+safeStr(booking.ScheduleCode, "-"), "", 0, "L", false, 0, "")

	// Passenger seat manifest list
	pdf.SetTextColor(100, 105, 112)
	pdf.SetFont("Helvetica", "", 7)
	pdf.SetXY(13, 74)
	pdf.CellFormat(115, 4, "DAFTAR PENUMPANG & KURSI", "", 0, "L", false, 0, "")
	y := 78.5
	for i, seat := range seats {
		if i >= 4 {
			break
		}
		pdf.SetTextColor(26, 29, 35)
		pdf.SetFont("Helvetica", "B", 8.5)
		pdf.SetXY(13, y)
		pdf.CellFormat(12, 4.5, seat.SeatNumber, "", 0, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 8.5)
		pdf.CellFormat(100, 4.5, truncateRunes(seat.PassengerName, 42), "", 0, "L", false, 0, "")
		y += 5
	}

	// Fleet, Payment & Total block
	pdf.SetDrawColor(220, 217, 210)
	pdf.Line(13, 101, 145, 101)
	pdf.SetTextColor(100, 105, 112)
	pdf.SetFont("Helvetica", "", 7)
	pdf.SetXY(13, 103.5)
	pdf.CellFormat(65, 4, "ARMADA & PENGEMUDI", "", 0, "L", false, 0, "")
	pdf.SetXY(82, 103.5)
	pdf.CellFormat(63, 4, "PEMBAYARAN", "", 0, "L", false, 0, "")

	pdf.SetTextColor(26, 29, 35)
	pdf.SetFont("Helvetica", "B", 8.5)
	pdf.SetXY(13, 108)
	fleetInfo := safeStr(booking.VehiclePlate, "Unit Dialokasikan")
	if booking.DriverName != "" {
		fleetInfo += " | " + truncateRunes(booking.DriverName, 18)
	}
	pdf.CellFormat(66, 4.5, fleetInfo, "", 0, "L", false, 0, "")
	pdf.SetXY(82, 108)
	pdf.CellFormat(63, 4.5, fmt.Sprintf("%s  (%s)", formatIDRPDF(booking.TotalAmount), strings.ToUpper(booking.PaymentMethod)), "", 0, "L", false, 0, "")

	// Payment Status stamp
	if booking.PaymentStatus == "paid" {
		pdf.SetFillColor(232, 246, 238)
		pdf.SetDrawColor(27, 107, 70)
		pdf.SetTextColor(27, 107, 70)
	} else {
		pdf.SetFillColor(254, 242, 238)
		pdf.SetDrawColor(196, 61, 32)
		pdf.SetTextColor(196, 61, 32)
	}
	pdf.SetLineWidth(0.35)
	pdf.Rect(13, 115.5, 54, 7.5, "DF")
	pdf.SetFont("Helvetica", "B", 8)
	pdf.SetXY(13, 115.5)
	payBadge := "LUNAS / SIAP NAIK"
	if booking.PaymentStatus == "pending_verification" {
		payBadge = "MENUNGGU VERIFIKASI ADMIN"
	} else if booking.PaymentStatus != "paid" {
		payBadge = "BELUM LUNAS (" + strings.ToUpper(booking.PaymentStatus) + ")"
	}
	pdf.CellFormat(54, 7.5, payBadge, "", 0, "C", false, 0, "")

	// Right column: QR Code + Code128 Barcode + Booking Code
	verifyURL := strings.TrimRight(baseURL, "/") + "/cek-tiket/" + booking.BookingCode
	if verifyURL == "/cek-tiket/"+booking.BookingCode {
		verifyURL = booking.BookingCode
	}
	qrKey := barcode.RegisterQR(pdf, verifyURL, qr.M, qr.Auto)
	barcode.Barcode(pdf, qrKey, 162, 57, 32, 32, false)

	pdf.SetTextColor(26, 29, 35)
	pdf.SetFont("Courier", "B", 10)
	pdf.SetXY(152, 91)
	pdf.CellFormat(50, 5, booking.BookingCode, "", 0, "C", false, 0, "")

	key128 := barcode.RegisterCode128(pdf, booking.BookingCode)
	barcode.Barcode(pdf, key128, 152, 97.5, 48, 12, false)

	pdf.SetTextColor(100, 105, 112)
	pdf.SetFont("Helvetica", "", 6.5)
	pdf.SetXY(152, 111.5)
	pdf.CellFormat(48, 4, "Scan QR saat check-in di pool", "", 0, "C", false, 0, "")

	// Footer instruction line
	pdf.SetDrawColor(26, 29, 35)
	pdf.Line(8, 127, 202, 127)
	pdf.SetTextColor(90, 96, 104)
	pdf.SetFont("Helvetica", "", 7)
	pdf.SetXY(13, 129.5)
	pdf.CellFormat(184, 5, "Harap hadir di pool keberangkatan minimal 20 menit sebelum jadwal. Bagasi kabin maksimal 15 kg per penumpang.", "", 0, "L", false, 0, "")

	return pdfBytes(pdf)
}

// BuildTripManifestPDF generates an A4 portrait manifest for the driver and pool dispatcher.
func BuildTripManifestPDF(company models.CompanySetting, sched models.ScheduleDetail, seats []models.BookingSeatDetail) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(14, 14, 14)
	pdf.SetAutoPageBreak(true, 16)
	pdf.AddPage()

	// Header
	pdf.SetFillColor(26, 29, 35)
	pdf.Rect(14, 14, 182, 18, "F")
	logoShift := drawBrandLogoPDF(pdf, company, 18, 16.5, 13)
	pdf.SetTextColor(248, 246, 241)
	pdf.SetFont("Helvetica", "B", 13)
	pdf.SetXY(19+logoShift, 17)
	pdf.CellFormat(115-logoShift, 6, strings.ToUpper(safeStr(company.CompanyName, "LINTAS EKSEKUTIF")), "", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetXY(19+logoShift, 23.5)
	pdf.CellFormat(115-logoShift, 4.5, "MANIFEST PENUMPANG & CHECKLIST KEBERANGKATAN", "", 0, "L", false, 0, "")

	pdf.SetFont("Courier", "B", 11)
	pdf.SetXY(136, 19.5)
	pdf.CellFormat(55, 6, sched.ScheduleCode, "", 0, "R", false, 0, "")

	// Trip metadata grid
	pdf.SetFillColor(244, 241, 234)
	pdf.SetDrawColor(200, 196, 186)
	pdf.Rect(14, 35, 182, 24, "DF")
	pdf.SetTextColor(26, 29, 35)
	pdf.SetFont("Helvetica", "B", 9.5)
	pdf.SetXY(18, 38)
	pdf.CellFormat(95, 5, fmt.Sprintf("%s (%s)  ->  %s (%s)", sched.OriginCity, sched.OriginPoolCode, sched.DestinationCity, sched.DestinationPoolCode), "", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetXY(18, 44)
	pdf.CellFormat(95, 4.5, fmt.Sprintf("Tanggal: %s  |  Berangkat: %s WIB  |  Tiba: %s WIB", sched.DepartureDate, sched.DepartureTime, sched.ArrivalTime), "", 0, "L", false, 0, "")
	pdf.SetXY(18, 49.5)
	pdf.CellFormat(95, 4.5, fmt.Sprintf("Kelas: %s  |  Peron: %s", sched.FleetClassName, safeStr(sched.BoardingGate, "Peron 1")), "", 0, "L", false, 0, "")

	pdf.SetXY(118, 38)
	pdf.SetFont("Helvetica", "B", 8.5)
	pdf.CellFormat(74, 5, fmt.Sprintf("Armada: %s (%s)", safeStr(sched.VehicleCode, "Belum Assigned"), safeStr(sched.VehiclePlate, "-")), "", 0, "R", false, 0, "")
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetXY(118, 44)
	pdf.CellFormat(74, 4.5, "Pengemudi: "+safeStr(sched.DriverName, "Belum Assigned"), "", 0, "R", false, 0, "")
	pdf.SetXY(118, 49.5)
	pdf.SetFont("Helvetica", "B", 9)
	pdf.CellFormat(74, 4.5, fmt.Sprintf("Okupansi: %d / %d Kursi", sched.BookedSeats, sched.TotalSeats), "", 0, "R", false, 0, "")

	// Seat table
	allSeats := ExtractSeatNumbers(sched.SeatLayout)
	seatMap := map[string]models.BookingSeatDetail{}
	for _, s := range seats {
		if s.Status != "cancelled" {
			seatMap[s.SeatNumber] = s
		}
	}

	pdf.SetY(65)
	pdf.SetFillColor(26, 29, 35)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 8)
	cols := []struct {
		Title string
		W     float64
		Align string
	}{
		{"Kursi", 16, "C"},
		{"Kode Booking", 36, "L"},
		{"Nama Penumpang", 52, "L"},
		{"No. HP", 30, "L"},
		{"Bayar", 24, "C"},
		{"Check-In / Paraf", 24, "C"},
	}
	for _, c := range cols {
		pdf.CellFormat(c.W, 7.5, c.Title, "1", 0, c.Align, true, 0, "")
	}
	pdf.Ln(-1)

	pdf.SetTextColor(26, 29, 35)
	pdf.SetDrawColor(210, 206, 198)
	for i, seatCode := range allSeats {
		fill := i%2 == 1
		if fill {
			pdf.SetFillColor(248, 247, 243)
		} else {
			pdf.SetFillColor(255, 255, 255)
		}
		info, occupied := seatMap[seatCode]
		pdf.SetFont("Helvetica", "B", 9)
		pdf.CellFormat(16, 8, seatCode, "1", 0, "C", fill, 0, "")
		pdf.SetFont("Helvetica", "", 8.5)
		if !occupied {
			pdf.SetTextColor(145, 150, 156)
			pdf.CellFormat(36, 8, "-", "1", 0, "L", fill, 0, "")
			pdf.CellFormat(52, 8, "(Kursi Kosong)", "1", 0, "L", fill, 0, "")
			pdf.CellFormat(30, 8, "-", "1", 0, "L", fill, 0, "")
			pdf.CellFormat(24, 8, "-", "1", 0, "C", fill, 0, "")
			pdf.CellFormat(24, 8, "[   ]", "1", 0, "C", fill, 0, "")
			pdf.SetTextColor(26, 29, 35)
		} else {
			pdf.SetFont("Courier", "B", 8)
			pdf.CellFormat(36, 8, info.BookingCode, "1", 0, "L", fill, 0, "")
			pdf.SetFont("Helvetica", "", 8.5)
			pdf.CellFormat(52, 8, truncateRunes(info.PassengerName, 26), "1", 0, "L", fill, 0, "")
			pdf.CellFormat(30, 8, truncateRunes(info.PassengerPhone, 15), "1", 0, "L", fill, 0, "")
			payTxt := "BELUM"
			if info.PaymentStatus == "paid" {
				payTxt = "LUNAS"
			}
			pdf.CellFormat(24, 8, payTxt, "1", 0, "C", fill, 0, "")
			chk := "[   ]"
			if info.Status == "checked_in" || info.Status == "boarded" {
				chk = "[ OK ]"
			}
			pdf.CellFormat(24, 8, chk, "1", 0, "C", fill, 0, "")
		}
		pdf.Ln(-1)
	}

	// Sign-off boxes
	pdf.Ln(10)
	y := pdf.GetY()
	if y < 235 {
		pdf.SetDrawColor(160, 160, 160)
		pdf.SetFont("Helvetica", "", 8.5)
		pdf.SetXY(14, y)
		pdf.CellFormat(56, 5, "Petugas Loket / Dispatcher,", "", 0, "C", false, 0, "")
		pdf.SetXY(77, y)
		pdf.CellFormat(56, 5, "Pengemudi Armada,", "", 0, "C", false, 0, "")
		pdf.SetXY(140, y)
		pdf.CellFormat(56, 5, "Petugas Pool Tujuan,", "", 0, "C", false, 0, "")

		pdf.Line(18, y+22, 66, y+22)
		pdf.Line(81, y+22, 129, y+22)
		pdf.Line(144, y+22, 192, y+22)

		pdf.SetFont("Helvetica", "", 7.5)
		pdf.SetTextColor(110, 115, 122)
		pdf.SetXY(14, y+23.5)
		pdf.CellFormat(56, 4, "Dicetak: "+time.Now().Format("02 Jan 2006 15:04"), "", 0, "C", false, 0, "")
		pdf.SetXY(77, y+23.5)
		pdf.CellFormat(56, 4, safeStr(sched.DriverName, "Nama & Tanda Tangan"), "", 0, "C", false, 0, "")
		pdf.SetXY(140, y+23.5)
		pdf.CellFormat(56, 4, "Konfirmasi Kedatangan", "", 0, "C", false, 0, "")
	}

	return pdfBytes(pdf)
}

// BuildInvoicePDF generates an A4 corporate travel invoice PDF.
func BuildInvoicePDF(company models.CompanySetting, inv models.InvoiceDetail, customer models.Customer, bookings []models.BookingDetail, payments []models.Payment) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(14, 14, 14)
	pdf.SetAutoPageBreak(true, 16)
	pdf.AddPage()

	// Header
	pdf.SetFillColor(26, 29, 35)
	pdf.Rect(14, 14, 182, 20, "F")
	logoShift := drawBrandLogoPDF(pdf, company, 18, 17, 14)
	pdf.SetTextColor(248, 246, 241)
	pdf.SetFont("Helvetica", "B", 13)
	pdf.SetXY(19+logoShift, 17)
	pdf.CellFormat(110-logoShift, 6, strings.ToUpper(safeStr(company.CompanyName, "LINTAS EKSEKUTIF")), "", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8)
	pdf.SetXY(19+logoShift, 24)
	pdf.CellFormat(110-logoShift, 4.5, truncateRunes(company.Address, 62), "", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "B", 14)
	pdf.SetXY(136, 17.5)
	pdf.CellFormat(55, 6, "INVOICE KORPORAT", "", 0, "R", false, 0, "")
	pdf.SetFont("Courier", "B", 10)
	pdf.SetXY(136, 24)
	pdf.CellFormat(55, 5, inv.InvoiceNumber, "", 0, "R", false, 0, "")

	// Client + Invoice metadata
	pdf.SetTextColor(26, 29, 35)
	pdf.SetFont("Helvetica", "B", 9)
	pdf.SetXY(14, 40)
	pdf.CellFormat(100, 5, "Ditagihkan Kepada:", "", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "B", 10.5)
	pdf.SetXY(14, 45.5)
	pdf.CellFormat(105, 5, customer.Name, "", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetXY(14, 51)
	pdf.MultiCell(105, 4.3, safeStr(customer.Address, "-")+"\nTelp: "+customer.Phone+"  |  "+safeStr(customer.Email, "-"), "", "L", false)

	pdf.SetXY(130, 40)
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.CellFormat(32, 5, "Tgl Terbit", "", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "B", 8.5)
	pdf.CellFormat(34, 5, inv.IssueDate, "", 0, "R", false, 0, "")
	pdf.SetXY(130, 45.5)
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.CellFormat(32, 5, "Jatuh Tempo", "", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "B", 8.5)
	pdf.CellFormat(34, 5, inv.DueDate, "", 0, "R", false, 0, "")
	pdf.SetXY(130, 51)
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.CellFormat(32, 5, "Status", "", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "B", 8.5)
	pdf.CellFormat(34, 5, strings.ToUpper(inv.Status), "", 0, "R", false, 0, "")

	// Bookings table
	pdf.SetY(68)
	pdf.SetFillColor(26, 29, 35)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 8)
	pdf.CellFormat(34, 7, "Kode Booking", "1", 0, "L", true, 0, "")
	pdf.CellFormat(24, 7, "Tanggal", "1", 0, "L", true, 0, "")
	pdf.CellFormat(46, 7, "Rute & Kelas", "1", 0, "L", true, 0, "")
	pdf.CellFormat(44, 7, "Penumpang & Kursi", "1", 0, "L", true, 0, "")
	pdf.CellFormat(34, 7, "Total", "1", 0, "R", true, 0, "")
	pdf.Ln(-1)

	pdf.SetTextColor(26, 29, 35)
	pdf.SetDrawColor(215, 212, 204)
	for i, b := range bookings {
		fill := i%2 == 1
		if fill {
			pdf.SetFillColor(248, 247, 243)
		} else {
			pdf.SetFillColor(255, 255, 255)
		}
		pdf.SetFont("Courier", "B", 8)
		pdf.CellFormat(34, 7, b.BookingCode, "1", 0, "L", fill, 0, "")
		pdf.SetFont("Helvetica", "", 8)
		pdf.CellFormat(24, 7, b.DepartureDate, "1", 0, "L", fill, 0, "")
		pdf.CellFormat(46, 7, fmt.Sprintf("%s->%s (%s)", b.OriginPoolCode, b.DestinationPoolCode, b.FleetClassCode), "1", 0, "L", fill, 0, "")
		pdf.CellFormat(44, 7, truncateRunes(fmt.Sprintf("%s [%s]", b.PassengerName, b.SeatNumbers), 24), "1", 0, "L", fill, 0, "")
		pdf.CellFormat(34, 7, formatIDRPDF(b.TotalAmount), "1", 0, "R", fill, 0, "")
		pdf.Ln(-1)
	}

	// Totals summary
	pdf.Ln(6)
	summaryRows := []struct {
		Label string
		Val   int64
		Bold  bool
	}{
		{"Subtotal Perjalanan", inv.Subtotal, false},
		{"Diskon", -inv.DiscountAmount, false},
		{"PPN / Pajak", inv.TaxAmount, false},
		{"Total Tagihan", inv.TotalAmount, true},
		{"Sudah Dibayar", inv.PaidAmount, false},
		{"Sisa Tagihan", max(0, inv.TotalAmount-inv.PaidAmount), true},
	}
	for _, sr := range summaryRows {
		if sr.Bold {
			pdf.SetFont("Helvetica", "B", 9)
		} else {
			pdf.SetFont("Helvetica", "", 8.5)
		}
		pdf.SetX(122)
		pdf.CellFormat(36, 5.5, sr.Label, "", 0, "L", false, 0, "")
		pdf.CellFormat(38, 5.5, formatIDRPDF(sr.Val), "", 0, "R", false, 0, "")
		pdf.Ln(-1)
	}

	// Bank payment box
	pdf.Ln(6)
	pdf.SetFillColor(244, 241, 234)
	pdf.SetDrawColor(200, 196, 186)
	pdf.Rect(14, pdf.GetY(), 182, 18, "DF")
	pdf.SetFont("Helvetica", "B", 8.5)
	pdf.SetXY(18, pdf.GetY()+3)
	pdf.CellFormat(174, 4.5, "Instruksi Pembayaran Transfer:", "", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetXY(18, pdf.GetY()+5)
	pdf.CellFormat(174, 4.5, fmt.Sprintf("%s  |  No. Rek: %s  |  a.n. %s", safeStr(company.BankName, "BCA"), safeStr(company.BankAccountNumber, "-"), safeStr(company.BankAccountHolder, company.CompanyName)), "", 0, "L", false, 0, "")

	_ = payments
	return pdfBytes(pdf)
}

// BuildFinanceReportPDF generates an A4 financial and occupancy report PDF.
func BuildFinanceReportPDF(company models.CompanySetting, rep *FinanceReport) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(14, 14, 14)
	pdf.SetAutoPageBreak(true, 16)
	pdf.AddPage()

	pdf.SetFillColor(26, 29, 35)
	pdf.Rect(14, 14, 182, 18, "F")
	logoShift := drawBrandLogoPDF(pdf, company, 18, 16.5, 13)
	pdf.SetTextColor(248, 246, 241)
	pdf.SetFont("Helvetica", "B", 13)
	pdf.SetXY(19+logoShift, 17)
	pdf.CellFormat(110-logoShift, 6, strings.ToUpper(safeStr(company.CompanyName, "LINTAS EKSEKUTIF")), "", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetXY(19+logoShift, 23.5)
	pdf.CellFormat(110-logoShift, 4.5, "LAPORAN KEUANGAN & OKUPANSI TRAVEL", "", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetXY(136, 20)
	pdf.CellFormat(55, 5, rep.FromDate+" s/d "+rep.ToDate, "", 0, "R", false, 0, "")

	// KPI strip
	kpis := []struct {
		Label string
		Value string
	}{
		{"Total Omzet Tiket", formatIDRPDF(rep.TotalRevenue)},
		{"Biaya Operasional", formatIDRPDF(rep.TotalExpenses)},
		{"Laba Bersih", formatIDRPDF(rep.NetProfit)},
		{"Okupansi Kursi", fmt.Sprintf("%.1f%% (%d pnp)", rep.OccupancyPercent, rep.TotalPassengers)},
	}
	pdf.SetY(38)
	for i, k := range kpis {
		x := 14.0 + float64(i)*46.0
		pdf.SetFillColor(244, 241, 234)
		pdf.SetDrawColor(200, 196, 186)
		pdf.Rect(x, 38, 44, 16, "DF")
		pdf.SetTextColor(100, 105, 112)
		pdf.SetFont("Helvetica", "", 7)
		pdf.SetXY(x+2.5, 40)
		pdf.CellFormat(39, 4, k.Label, "", 0, "L", false, 0, "")
		pdf.SetTextColor(26, 29, 35)
		pdf.SetFont("Helvetica", "B", 9.5)
		pdf.SetXY(x+2.5, 45.5)
		pdf.CellFormat(39, 5, k.Value, "", 0, "L", false, 0, "")
	}

	renderCategoryTable := func(title string, items []CategoryTotal) {
		pdf.Ln(8)
		pdf.SetTextColor(26, 29, 35)
		pdf.SetFont("Helvetica", "B", 10)
		pdf.CellFormat(182, 6, title, "", 0, "L", false, 0, "")
		pdf.Ln(-1)

		pdf.SetFillColor(26, 29, 35)
		pdf.SetTextColor(255, 255, 255)
		pdf.SetFont("Helvetica", "B", 8)
		pdf.CellFormat(112, 6.5, "Kategori", "1", 0, "L", true, 0, "")
		pdf.CellFormat(30, 6.5, "Jumlah", "1", 0, "R", true, 0, "")
		pdf.CellFormat(40, 6.5, "Nominal", "1", 0, "R", true, 0, "")
		pdf.Ln(-1)

		pdf.SetTextColor(26, 29, 35)
		pdf.SetFont("Helvetica", "", 8.5)
		for i, item := range items {
			fill := i%2 == 1
			if fill {
				pdf.SetFillColor(248, 247, 243)
			} else {
				pdf.SetFillColor(255, 255, 255)
			}
			pdf.CellFormat(112, 6.5, truncateRunes(item.Label, 50), "1", 0, "L", fill, 0, "")
			pdf.CellFormat(30, 6.5, fmt.Sprintf("%d", item.Count), "1", 0, "R", fill, 0, "")
			pdf.CellFormat(40, 6.5, formatIDRPDF(item.Total), "1", 0, "R", fill, 0, "")
			pdf.Ln(-1)
		}
	}

	pdf.SetY(58)
	renderCategoryTable("Pendapatan per Kelas Armada", rep.RevenueByClass)
	renderCategoryTable("Pendapatan per Pool Keberangkatan", rep.RevenueByPool)
	renderCategoryTable("Rincian Biaya Operasional", rep.ExpensesByCategory)

	return pdfBytes(pdf)
}
