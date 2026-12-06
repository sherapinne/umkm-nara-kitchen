# Website quality guidelines

Use [DESIGN.MD](DESIGN.MD) for visual style, responsive layout, and component presentation. Use these guidelines when writing interface copy, implementing features, or reviewing code. Business behavior and role permissions are defined in [PRD.MD](PRD.MD); database structure and integrity rules are defined in [DATABASE.MD](DATABASE.MD).

## Interface copy

- Write in clear Indonesian. Use sentence case: **Simpan perubahan**, not **Simpan Perubahan**.
- Label actions by what they do: **Tambah bahan**, **Konfirmasi transaksi**, **Unduh laporan**.
- Address customers as "kamu" consistently.
- Remove descriptions that repeat the heading. Keep units, limits, and warnings people need.
- Put errors next to the field or action. Say what went wrong and what to do.
- Use consistent wording for the same business concept across customer and internal pages.
- Use clear customer-facing labels while preserving exact database status values in backend logic.
- Avoid vague labels such as Click here, filler text, and descriptions that merely repeat a heading.
- Keep field labels visible. Include units, required-field indicators, limits, and warnings when users need them to make a decision.
- Put validation errors next to the affected field or action. Explain what is wrong and how to fix it.
- Distinguish between an order being saved in the system and a WhatsApp message being sent. - - The application cannot claim that WhatsApp received a message unless an actual supported integration confirms it.
- Use `Ambil di outlet` or `Diantar` consistently for fulfillment choices, with a delivery address required when Delivery is selected.

### Terms

| Use | Do not mix with |
| :--- | :--- |
| Pesanan | Order, transaksi pesanan |
| Menu | Produk |
| Bahan baku | Item, barang |
| Sumber pesanan | Saluran, channel |
| Karaage | Kaarage |
| Kedaluwarsa | Kadaluwarsa, expired |
| Masuk, Daftar, Keluar | Sign In, Sign Up, Logout |

### Messages

| Situation | Message |
| :--- | :--- |
| Wrong credentials | Username atau password salah |
| Empty required field | Nama wajib diisi. (use the field name) |
| Invalid quantity | Masukkan jumlah 1 sampai 99. |
| Delivery without address | Isi alamat pengantaran. |
| Empty cart | Pilih menu terlebih dahulu. |
| Menu became unavailable | Menu ini sedang tidak tersedia. Hapus dari pesanan untuk melanjutkan. |
| Save failed | Pesanan belum tersimpan. Coba lagi. |
| Stock usage too large | Jumlah melebihi sisa stok. |
| No access | Akses ditolak |

## Formats

| Data | Format | Example |
| :--- | :--- | :--- |
| Money | `Rp`, dot separators, no decimals | `Rp39.000` |
| Date | Day, month name, year | 21 November 2026 |
| Date in tables | `dd/mm/yyyy` | 21/11/2026 |
| Time | 24-hour, `WIB` | 14.20 WIB |
| Order number | `#` and daily sequence for display | #025 |
| Quantity | Number and unit | 5 potong |

The stored `nomor_pesanan` stays unique across days, for example `20261121-025`.

## WhatsApp message

Build the message on the server from the saved order, then URL-encode it.

```text
Halo Nara's Kitchen, saya mau pesan:
No. pesanan: 20261121-025
2x Rice Bowl Ayam Geprek
1x Rice Bowl Ayam Karaage

Total: Rp39.000
Nama: Nisa
Pengambilan: Ambil di outlet

Terima kasih!
```

Add `Alamat:` for delivery and `Catatan:` only when filled.

## Behaviour

- Give every visible button and link a working action. Omit unavailable features.
- Show success only after the server confirms it.
- Disable **Konfirmasi transaksi** and **Kirim pesanan lewat WhatsApp** while saving.
- Ask for confirmation before cancelling an order, and require a reason.
- Ask before **Kosongkan pesanan** when the cart has items.
- Keep entered values when validation fails.
- Clear a field's error when the user edits it.
- Handle empty results, such as "Belum ada pesanan pada tanggal ini."

## Demo data

- Mark sample records as demo data ("data contoh").
- Calculate every total, count, and chart from the same records. Never type totals by hand.
- Check sample totals: 1x Geprek and 2x Karaage is Rp42.000; 2x Katsu and 1x Karaage is Rp49.000; 2x Katsu and 1x Geprek is Rp46.000.

## Accessibility

- Complete the main task with a keyboard.
- Use semantic buttons, labels, and table headers.
- Pair every status color with a text label.
- Keep touch targets at least `40px`.
- Give menu photos and icon-only buttons text alternatives.

## Code and comments

- Use clear names, semantic HTML, and existing Bootstrap components.
- Keep business rules in the appropriate backend/service layer; do not rely on browser-side - checks for authorization, price calculation, or stock integrity.
- Recalculate prices and totals on the server. Never trust prices or totals submitted by the browser.
- Use database transactions for multi-table writes.
- Protect order creation from duplicate submissions using the idempotency behavior defined in PRD.MD and DATABASE.MD.
- Keep comments that explain non-obvious business rules, compatibility constraints, or security decisions.
- Remove comments that merely narrate routine code.
- Avoid introducing an abstraction that has only one use and no clear benefit.

## What makes the site reliable

- Use believable sample records and clearly mark them as demo data.
- Never present invented sales, testimonials, stock quantities, or activity as real business data.
- Every visible link and button must have a working destination or action.
- Omit controls for features that are not available in the current release.
- Show success only after the operation succeeds.
- Handle empty results, invalid input, permission errors, and failed actions.
- Prevent duplicate order creation when a customer double-clicks or retries a submission.
- Keep historical transaction details stable when menu prices change.
- Preserve order and inventory history; do not expose permanent-delete actions where the project rules prohibit deletion.

## Security and access

- Enforce authentication and role permissions on the server for every protected route.
- Do not treat a client-side role selector or hidden navigation item as an authorization mechanism.
- Hash passwords using the configured password-hashing method.
- Store only a session-token hash in the database; keep the raw session token in the protected cookie.
- Do not expose internal-only reports or inventory controls to customers.
- Do not expose owner-only information to other roles.

## Before shipping

- Open the customer and internal pages on desktop and mobile.
- Complete the main customer order flow and cashier transaction flow.
- Test keyboard navigation and visible focus.
- Test empty states, invalid inputs, failed requests, and permission-denied responses.
- Verify that order totals are calculated by the server.
- Verify that repeated submissions do not create duplicate orders.
- Verify that menu price changes do not alter historical order details.
- Verify that stock movements cannot create negative stock.
- Remove unsupported claims, nonfunctional controls, placeholder copy, and comments that add no information.
