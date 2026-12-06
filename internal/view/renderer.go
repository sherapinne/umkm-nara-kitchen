package view

import (
	"bytes"
	"fmt"
	"html/template"
	"math"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Renderer struct {
	templatesDir string
	funcMap      template.FuncMap
}

func NewRenderer(templatesDir string) *Renderer {
	return &Renderer{
		templatesDir: templatesDir,
		funcMap: template.FuncMap{
			"foto":   foto,
			"rp":     rupiah,
			"waktu":  formatWaktu,
			"judul":  judul,
			"lower":  strings.ToLower,
			"stcls":  statusClass,
			"metode": metode,
		},
	}
}

// RenderAuth menampilkan halaman autentikasi yang menggunakan template "page".
func (r *Renderer) RenderAuth(w http.ResponseWriter, page string, data any) error {
	files := []string{
		filepath.Join(r.templatesDir, "style.html"),
		filepath.Join(r.templatesDir, "auth", page),
	}

	tmpl, err := template.New("auth").Funcs(r.funcMap).ParseFiles(files...)
	if err != nil {
		return fmt.Errorf("parse auth template: %w", err)
	}

	return executeTemplate(w, tmpl, "page", data)
}

// RenderApp menampilkan halaman aplikasi dengan layout dashboard.
func (r *Renderer) RenderApp(w http.ResponseWriter, contentFile string, data any) error {
	files := []string{
		filepath.Join(r.templatesDir, "style.html"),
		filepath.Join(r.templatesDir, "component/layout.html"),
		filepath.Join(r.templatesDir, "component/header.html"),
		filepath.Join(r.templatesDir, "component/sidebar.html"),
		filepath.Join(r.templatesDir, "component/footer.html"),
		filepath.Join(r.templatesDir, contentFile),
	}

	tmpl, err := template.New("app").Funcs(r.funcMap).ParseFiles(files...)
	if err != nil {
		return fmt.Errorf("parse app template: %w", err)
	}

	return executeTemplate(w, tmpl, "layout", data)
}

func executeTemplate(w http.ResponseWriter, tmpl *template.Template, name string, data any) error {
	var buf bytes.Buffer

	if err := tmpl.ExecuteTemplate(&buf, name, data); err != nil {
		return fmt.Errorf("execute template %s: %w", name, err)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, err := buf.WriteTo(w)
	return err
}

// foto mengembalikan nama file gambar berdasarkan nama menu.
func foto(nama any) string {
	n := strings.ToLower(fmt.Sprint(nama))

	switch {
	case strings.Contains(n, "geprek"):
		return "menu-geprek.png"
	case strings.Contains(n, "karaage"):
		return "menu-karaage.png"
	case strings.Contains(n, "katsu"):
		return "menu-katsu.png"
	case strings.Contains(n, "kulit"):
		return "menu-kulit.png"
	default:
		return ""
	}
}

// rupiah memformat angka menjadi mata uang Rupiah.
func rupiah(value any) string {
	var number float64

	switch v := value.(type) {
	case int:
		number = float64(v)
	case int32:
		number = float64(v)
	case int64:
		number = float64(v)
	case *int:
		if v == nil {
			return "Rp 0"
		}
		number = float64(*v)
	case *int64:
		if v == nil {
			return "Rp 0"
		}
		number = float64(*v)
	case float32:
		number = float64(v)
	case float64:
		number = v
	case string:
		number, _ = strconv.ParseFloat(v, 64)
	default:
		return "Rp 0"
	}

	n := int64(math.Round(number))
	negative := n < 0
	if negative {
		n = -n
	}

	s := strconv.FormatInt(n, 10)
	var result strings.Builder

	for i, digit := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			result.WriteByte('.')
		}
		result.WriteRune(digit)
	}

	if negative {
		return "-Rp " + result.String()
	}

	return "Rp " + result.String()
}

// formatWaktu memformat waktu ke tampilan Indonesia.
func formatWaktu(value any) string {
	switch v := value.(type) {
	case time.Time:
		return v.Format("02-01-2006 15:04")
	case *time.Time:
		if v == nil {
			return "-"
		}
		return v.Format("02-01-2006 15:04")
	case string:
		return v
	default:
		return fmt.Sprint(value)
	}
}

func judul(value any) string {
	s := strings.ToLower(strings.TrimSpace(fmt.Sprint(value)))
	if s == "" {
		return ""
	}
	if s == "menunggu_konfirmasi" {
		return "Menunggu pesanan"
	}
	s = strings.ReplaceAll(s, "_", " ")
	return strings.ToUpper(s[:1]) + s[1:]
}

func statusClass(value any) string {
	switch strings.ToUpper(fmt.Sprint(value)) {
	case "SELESAI", "LUNAS", "AKTIF":
		return "ok"
	case "DIBATALKAN", "HABIS", "TIDAK AKTIF":
		return "bad"
	case "DIPROSES", "MENUNGGU":
		return "pr"
	default:
		return ""
	}
}

func metode(value any) string {
	switch strings.ToUpper(fmt.Sprint(value)) {
	case "TUNAI":
		return "Tunai"
	case "QRIS":
		return "QRIS"
	case "TRANSFER":
		return "Transfer"
	case "":
		return "-"
	default:
		return fmt.Sprint(value)
	}
}
