package services

import (
	"fmt"
	"io"

	escpos "github.com/DevLumuz/go-escpos"
	"go.bug.st/serial"
)

type ReceiptData struct {
	TransactionID string
	Date          string
	Time          string
	TableNumber   string
	CustomerName  string
	Items         []ReceiptItem
	Total         int
	PaymentMethod string
	CashAmount    int
	Change        int
}

type ReceiptItem struct {
	Name     string
	Quantity int
	Price    int
}

type SerialPort struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	IsUSB       bool   `json:"is_usb"`
}

type PrinterService struct{}

func NewPrinterService() *PrinterService {
	return &PrinterService{}
}

func (s *PrinterService) ListPorts() ([]SerialPort, error) {
	ports, err := serial.GetPortsList()
	if err != nil {
		return nil, fmt.Errorf("failed to list serial ports: %w", err)
	}

	var result []SerialPort
	for _, p := range ports {
		isUSB := false
		desc := p

		if hasPrefix(p, "/dev/ttyUSB") || hasPrefix(p, "/dev/ttyACM") ||
			hasPrefix(p, "/dev/cu.usb") || hasPrefix(p, "/dev/cu.usbmodem") {
			isUSB = true
		}
		if hasPrefix(p, "/dev/rfcomm") {
			desc = p + " (Bluetooth)"
		}
		if isUSB {
			desc = p + " (USB)"
		}

		result = append(result, SerialPort{
			Name:        p,
			Description: desc,
			IsUSB:       isUSB,
		})
	}

	if len(result) == 0 {
		return []SerialPort{}, nil
	}

	return result, nil
}

func hasPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

func (s *PrinterService) PrintReceipt(portName string, data *ReceiptData) error {
	if portName == "" {
		return fmt.Errorf("printer port not configured")
	}

	mode := &serial.Mode{
		BaudRate: 9600,
		DataBits: 8,
		Parity:   serial.NoParity,
		StopBits: serial.OneStopBit,
	}

	port, err := serial.Open(portName, mode)
	if err != nil {
		return fmt.Errorf("failed to open printer port %s: %w", portName, err)
	}
	defer port.Close()

	return s.writeReceipt(port, data)
}

func (s *PrinterService) PrintReceiptToWriter(w io.ReadWriteCloser, data *ReceiptData) error {
	return s.writeReceipt(w, data)
}

func (s *PrinterService) writeReceipt(w io.ReadWriteCloser, data *ReceiptData) error {
	p := escpos.NewPrinter(w)

	p.Initialize()

	p.Justify(escpos.CenterJustify)
	p.SetBold(true)
	p.SetCharacterSize(1, 1)
	p.Println("TUMBERGIA")
	p.SetBold(false)
	p.SetCharacterSize(0, 0)
	p.Println("Tumbuh Bersama & Bahagia")
	p.Println("Sembungan, Wukirsari, Sleman")
	p.Println("================================")

	p.Justify(escpos.LeftJustify)
	p.Println(fmt.Sprintf("No. Nota  : %s", data.TransactionID))
	p.Println(fmt.Sprintf("Tanggal   : %s %s", data.Date, data.Time))

	if data.TableNumber != "" {
		p.Println(fmt.Sprintf("Meja      : %s", data.TableNumber))
	}
	if data.CustomerName != "" {
		p.Println(fmt.Sprintf("Pelanggan : %s", truncateStr(data.CustomerName, 24)))
	}
	p.Println("--------------------------------")

	for _, item := range data.Items {
		lineTotal := item.Price * item.Quantity
		name := truncateStr(item.Name, 22)
		p.Println(fmt.Sprintf("%dx %s", item.Quantity, name))
		p.Println(fmt.Sprintf("%15s %-10s", "", formatRupiah(lineTotal)))
	}

	p.Println("--------------------------------")

	p.SetBold(true)
	p.Println(fmt.Sprintf("%-15s %10s", "TOTAL", formatRupiah(data.Total)))
	p.SetBold(false)

	p.Println(fmt.Sprintf("%-15s %10s", "Pembayaran",
		func() string {
			if data.PaymentMethod == "cash" {
				return "TUNAI"
			}
			return "QRIS"
		}()))

	if data.PaymentMethod == "cash" && data.CashAmount > 0 {
		p.Println(fmt.Sprintf("%-15s %10s", "Uang Tunai", formatRupiah(data.CashAmount)))
		if data.Change >= 0 {
			p.Println(fmt.Sprintf("%-15s %10s", "Kembalian", formatRupiah(data.Change)))
		}
	}

	p.Println("================================")

	p.Justify(escpos.CenterJustify)
	p.Println("Terima Kasih")
	p.Println("Atas Kunjungan Anda")
	p.Println("")
	p.Println("Kritik & Saran")
	p.Println("TikTok : @warungtumbergia")
	p.Println("IG     : @tumbergia")

	p.FeedLines(3)
	p.Cut()

	return nil
}

func formatRupiah(amount int) string {
	if amount < 0 {
		return "-Rp " + formatInt(-amount)
	}
	return "Rp " + formatInt(amount)
}

func formatInt(n int) string {
	s := fmt.Sprintf("%d", n)
	result := ""
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			result += "."
		}
		result += string(c)
	}
	return result
}

func truncateStr(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-2] + ".."
}
