# Sistem Nara's Kitchen design guide

This document governs the shared visual language, application shell, and component presentation across Nara's Kitchen pages. The PRD defines routes, features, roles, navigation labels, and page content. A component does not need to appear on every page, but whenever it appears it must follow these rules.

## Required framework

Use Bootstrap 5.3 as the UI foundation. Load `style.css` after Bootstrap to apply this guide. Include the Bootstrap JavaScript bundle only where interactive Bootstrap components such as modals, dropdowns, or offcanvas navigation are used.

## Visual direction

Use a clean, approachable, food-business identity suitable for a small culinary business. The interface should make menu items, prices, order status, and operational actions easy to scan. Keep decoration secondary to the task. The public customer-facing experience may feel warmer and more welcoming than the internal cashier and owner workspace, but both

## Color

| Token | Color | Use |
| :--- | :--- | :--- |
| `--nk-brown` | `#2C1D14` | Sidebar top, brand panel, headings, body text, dark buttons |
| `--nk-brown-light` | `#8D6041` | Bottom of the sidebar and brand panel gradient |
| `--nk-cream` | `#FFF8EF` | Page canvas, selected navigation item |
| `--nk-surface` | `#FFFFFF` | Cards, panels, tables, inputs |
| `--nk-primary` | `#BF3D19` | Primary buttons, links, logo tile |
| `--nk-primary-dark` | `#8F2C10` | Primary hover and pressed |
| `--nk-coral` | `#E87D5F` | Selected borders, card outlines, quantity badges |
| `--nk-peach` | `#F6D5C2` | Selected chip fill, menu image placeholder |
| `--nk-muted` | `#6B584C` | Supporting text and placeholders |
| `--nk-divider` | `#E4DDD7` | Row separators |
| `--nk-control` | `#8C7B70` | Input borders |
| `--nk-whatsapp` | `#1F7A4A` | WhatsApp buttons only |

| Status | Fill / text | Labels |
| :--- | :--- | :--- |
| Positive | `#DDEFE3` / `#2F6B45` | Selesai, Tersedia, Lunas |
| Warning | `#FCEBC4` / `#7A5310` | Menunggu konfirmasi, Diproses, Menipis, Hampir kedaluwarsa |
| Critical | `#F4CCCC` / `#96302A` | Dibatalkan, Habis, Kedaluwarsa, inline errors |

**Contrast rule:** never put white text on coral (`#E87D5F`, about 2.8:1). Use brown text on coral, or white text on primary.

Gradients are allowed in two places only: the sidebar and brand panel (`#2C1D14` 30% to `#8D6041`), and the **Total penjualan** card (`#B8492C` to `#852912`).

## Typography

| Role | Style |
| :--- | :--- |
| Font, headings | Bricolage Grotesque 700 |
| Font, body and controls | DM Sans 400, 500, 700 |
| Page title | `clamp(2rem, 3.5vw, 2.75rem)`, brown |
| Panel title | `24px`, heading font |
| Card title, menu name | `16px`, weight 700 |
| Body | `15px`, `1.5` line height |
| Table and controls | `14px` |
| Metadata | `12px`, muted |
| Key figures | `clamp(2rem, 3vw, 2.75rem)`, tabular numerals |

The font names are matched by eye from the mockups; confirm them in the design file. Fall back to `system-ui, sans-serif`. Host font files in `static/vendor/`.

## Shape and elevation

| Element | Radius | Finish |
| :--- | :--- | :--- |
| Large cards and table panels | `24px` | White, `1px` coral outline, soft shadow |
| Menu cards | `16px` | White, soft shadow; `3px` coral outline when selected |
| Inputs | `10px` | White, `1px` control border |
| Buttons and filter chips | Pill | Minimum height `40px` |
| Sidebar items | `12px` | Minimum height `48px` |
| Status badges | Pill | `12px` bold text |

Soft shadow: `0 4px 12px rgba(44, 29, 20, .14)`. Do not stack heavier shadows.

## Layout

### Internal pages (kasir and owner)

| Viewport | Shell |
| :--- | :--- |
| `≥992px` | `232px` sticky brown sidebar; cream main area; no top header |
| `<992px` | `56px` brown top bar with menu button; sidebar becomes an offcanvas drawer |

- **Sidebar:** logo tile and name at the top, then navigation, then the account box with the signed-in role and a **Keluar** button at the bottom.
- **Navigation:** cream text at rest; cream fill with brown text for the current page. Show only the pages the role may open.

| Menu item | Kasir | Owner |
| :--- | :---: | :---: |
| Kasir | Yes | No |
| Riwayat pesanan | Yes | Yes |
| Laporan harian | Yes | Yes |
| Kelola menu | No | Yes |
| Stok bahan | No | Yes |

- **Main area:** padding `clamp(16px, 3vw, 40px)`. Page title and subtitle on the canvas, page actions on the right.
- **Right panel:** Kasir and Kelola menu use a white `360px` panel. Below `1200px` it moves under the main content; on Kasir a sticky bottom bar shows the total and opens it.

### Customer pages

Mobile first, single column, maximum width `480px`, centered on larger screens, `16px` side padding. No sidebar. The main action stays in a sticky bottom area.

### Sign-in pages

Two columns at `≥992px`: brand panel (45%) with logo and name, and a cream form area with a `420px` maximum form width. Below `992px`, the brand panel becomes a short band above the form.

The page must never scroll horizontally. Wide tables scroll inside their own wrapper.

## Components

- **Primary button:** primary fill, white text. One per view.
- **Dark button:** brown fill, white text, for secondary positive actions such as **Tambah menu** and **Selesai**.
- **Outline button:** white or transparent fill, brown text, coral or brown border.
- **Filter chips:** white at rest; brown fill with white text when selected.
- **Source and pickup selector:** outline at rest; peach fill, coral border, and bold text when selected.
- **Quantity stepper:** outlined minus and filled plus, each at least `40px`. Each has an accessible name that includes the menu name.
- **Menu card:** image, name, price. A coral badge shows the quantity in the cart. The whole card is a button.
- **Inputs:** visible label above; placeholder matches the field. Passwords have a show or hide button.
- **Tables:** bold header, white rows, `1px` dividers, `12px` cell padding, right-aligned money.
- **Summary cards:** label, large figure, one short line of context.
- **Bar rows:** label, bar, number. The number is always shown, so color is not the only cue.

## Page specifications

| Page | Content |
| :--- | :--- |
| Pilih peran | "Kamu masuk sebagai?" with **Pembeli** and **Admin** buttons |
| Masuk | Username, password, **Masuk**; **Daftar** link for pembeli only |
| Daftar | Username, email, nomor HP, password, **Daftar** |
| Beranda pelanggan | Brand banner, location, category chips, menu list, cart bar |
| Ringkasan pesanan | Items with steppers, nama, nomor HP, pengambilan, alamat if delivered, catatan, total, WhatsApp button |
| Konfirmasi WhatsApp | Message preview, **Buka WhatsApp**, **Ubah pesanan** |
| Kasir | Category chips, menu grid; panel with sumber, items, metode pembayaran, total, **Konfirmasi transaksi**, **Kosongkan pesanan** |
| Riwayat pesanan | Date picker, status chips with counts, table (No., jam, sumber, nama, pesanan, total, pembayaran, status, aksi), **Unduh laporan** |
| Laporan harian | Total penjualan, jumlah pesanan, menu terlaris, per sumber, porsi per menu, per metode pembayaran, riwayat transaksi |
| Kelola menu | Table with availability switch and edit button; panel with nama, kategori, harga, deskripsi, foto, **Simpan perubahan** |
| Stok bahan | Cards (total, menipis, habis, kedaluwarsa), search, **Tambah bahan**, batch table (bahan, tanggal masuk, tanggal kedaluwarsa, jumlah masuk, terpakai, sisa, status) |

Category chips come from `kategori_menu` (**Semua**, Rice Bowl, Tambahan, Minuman) and are the same on customer and cashier pages.

## Changes from the mockups

| Mockup | Build instead | Reason |
| :--- | :--- | :--- |
| "what are you?", "Sign In", "Sign Up" | Indonesian labels | One interface language |
| Google and phone sign-in buttons, and the screen showing only those two | Omit | Out of scope |
| Email and Nomor HP placeholders say "masukkan password anda" | Matching placeholders | Copy error |
| **+** button and "Tambahkan" cards on Kasir | Omit | Only the owner adds menu items, in Kelola menu |
| Kasir categories snack, makanan, minuman | Categories from the database | Match the customer page |
| No payment method on Kasir | Add selector | Required by the PRD |
| **Hapus** on order history | Omit | Orders are never deleted |
| **Hapus menu** | Availability switch | Menu items are never deleted |
| No "Menunggu konfirmasi" filter | Add chip | Web orders start in this status |
| Stock statuses "Bagus" and "Sedikit" | Tersedia and Menipis | Match the database |
| All sidebar items shown to a kasir | Role-aware navigation | Access rules |
| Prices written as `Rp 12.000,00` and `Rp 12.000` | `Rp12.000` everywhere | One money format |
| No logout control | **Keluar** in the account box | Required by the PRD |

## Review before shipping

- At `1366px`, check the sidebar, the right panel, and that no page scrolls horizontally.
- At `390px`, check the customer order flow, the top bar, and the offcanvas navigation.
- Check keyboard focus: `2px` outline with `3px` offset, brown on light backgrounds and cream on brown.
- Check that repeated components use the shared stylesheet.
