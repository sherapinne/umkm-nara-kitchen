
/* 
 * Layar tambahan Nara's Kitchen.
 * Teks diambil dari nama layer Figma.
 * Angka bertanda "contoh" adalah data contoh.
 */

// ==========================================
// KONFIGURASI DAN STATE
// ==========================================

const Rp = (n) => 'Rp ' + n.toLocaleString('id-ID');

let pay = 'Tunai';
let got = 50000;
let via = 'Ambil di outlet';
let cur = '';

const sel = () => MENU.filter((m) => m.qty);

const tot = () =>
    sel().reduce((a, m) => a + m.qty * m.price, 0);

// ==========================================
// NAVIGASI SIDEBAR
// ==========================================

const NAV = [
    ['kasir', 'Kasir', 'nav-kasir.png'],
    ['riwayat', 'Riwayat pesanan', 'nav-riwayat.png'],
    ['laporan', 'Laporan harian', 'nav-laporan.png'],
    ['kelola', 'Kelola menu', 'nav-menu.png'],
    ['stok', 'Stok Bahan', 'nav-stok.png'],
    ['profil', 'Profil', 'nav-profil.svg'],
];

// ==========================================
// HELPER KOMPONEN HTML
// ==========================================

const side = (a, o) => `
    <aside class="side grad">
        <div class="logo">
            <img src="assets/logo.png" alt="">
            <span>Nara's Kitchen</span>
        </div>

        <nav>
            ${NAV.map((n) => `
                <a class="${n[0] == a ? 'act' : ''}" href="#${n[0]}">
                    <img src="assets/${n[2]}" alt="">
                    ${n[1]}
                </a>
            `).join('')}
        </nav>

        <a href="#pilih" class="who" title="Klik untuk keluar / ganti role">
            <b>${o ? 'Admin' : 'Kasir'}</b>
            <small>Anda masuk sebagai ${o ? 'admin' : 'kasir'}</small>
            <span class="exit-hint">Keluar akun &rarr;</span>
        </a>
    </aside>
`;

const pg = (a, o, t, s, x, b) => `
    ${side(a, o)}

    <main class="pg">
        <div class="hd">
            <div>
                <h1>${t}</h1>
                <p class="sub">${s}</p>
            </div>

            ${x || ''}
        </div>

        ${b}
    </main>
`;

const F = (l, ph, v = '', t = 'text') => `
    <div class="field">
        <label>${l}</label>
        <div class="box">
            <input type="${t}" placeholder="${ph}" value="${v}">
        </div>
    </div>
`;

const TA = (l, ph) => `
    <div class="field">
        <label>${l}</label>
        <div class="box ta">
            <textarea placeholder="${ph}"></textarea>
        </div>
    </div>
`;

const A = (...b) => `
    <div class="ac">
        ${b.join('')}
    </div>
`;

const B = (t, h, c = '') => `
    <a class="bt ${c}" href="#${h}">${t}</a>
`;

const cd = (t, s, b, x = '') => `
    <section class="cd ${x}">
        <h3>${t}</h3>
        <p class="s">${s}</p>
        ${b}
    </section>
`;

const tb = (h, r) => `
    <table class="tb">
        <tr>
            ${h.map((x) => `<th>${x}</th>`).join('')}
        </tr>

        ${r.map((q) => `
            <tr>
                ${q.map((c) => `<td>${c}</td>`).join('')}
            </tr>
        `).join('')}
    </table>
`;

const tag = (t) => `
    <span class="st ${
        {
            Selesai: 'ok',
            Lunas: 'ok',
            Aktif: 'ok',
            Bagus: 'ok',
            Diproses: 'pr',
            Sedikit: 'pr',
            'Hampir Kadaluwarsa': 'pr',
        }[t] || 'bad'
    }">
        ${t}
    </span>
`;

const kv = (o) => o.map(([k, v]) => `
    <div class="kv">
        <span>${k}</span>
        <b>${v}</b>
    </div>
`).join('');

const chips = (a, on) => `
    <div class="chips">
        ${a.map((c) => `
            <button class="chip ${c == on ? 'on' : ''}">
                ${c}
            </button>
        `).join('')}
    </div>
`;

const grid = (l, r) => `
    <div class="g">
        <div>${l}</div>
        <div class="col">${r}</div>
    </div>
`;

const auth = (h, s, b) => `
    <div class="brand-panel grad" style="display:flex">
        <img src="assets/logo-big.png" alt="">
        <h2>Nara's Kitchen</h2>
    </div>

    <div class="form-pane">
        <div class="form">
            <h1>${h}</h1>
            <p class="sub">${s}</p>
            ${b}
        </div>
    </div>
`;

const GOOG = `
    <div class="div">
        <i></i>atau<i></i>
    </div>

    <a class="btn g" href="#">
        <img src="assets/google.svg" alt="">
        Lanjutkan dengan Google
    </a>
`;


// ==========================================
// DATA CONTOH
// ==========================================

const ORD = [
    ['#025', '14.20', 'Outlet', '1x Ayam Geprek, 2x Kulit Ayam', 32000, 'Diproses'],
    ['#024', '13.52', 'WhatsApp', '2x Katsu, 1x Karaage', 59000, 'Selesai'],
    ['#023', '13.50', 'ShopeeFood', '2x Katsu, 1x Ayam Geprek', 56000, 'Selesai'],
    ['#022', '13.48', 'WhatsApp', '2x Geprek, 1x Katsu', 41000, 'Dibatalkan'],
];

const itemsTb = () => {
    const s = sel();

    return (
        tb(
            ['Menu', 'Jumlah', 'Subtotal'],
            s.map((m) => [
                `<b>${m.name}</b><br><small>${Rp(m.price)} / porsi</small>`,
                m.qty + 'x',
                Rp(m.qty * m.price),
            ])
        ) +
        kv([
            ['Jumlah item', s.reduce((a, m) => a + m.qty, 0)],
            ['Total pembelian', Rp(tot())],
        ])
    );
};

const topbar = `
    <header class="tp">
        <b>Nara's Kitchen</b>
        <span>Buka hari ini • 09.00 – 21.00 WIB</span>
    </header>
`;

const DESC = {
    geprek: 'Nasi, ayam geprek, sambal, dan lalapan segar.',
    karaage: 'Nasi dengan ayam karaage dan saus pilihan.',
    katsu: 'Nasi dengan ayam katsu renyah dan saus.',
    kulit: 'Kulit ayam krispi, cocok untuk camilan.',
};

// ==========================================
// KONFIGURASI DIALOG
// ==========================================

const DLG = {
    selesai: [
        'Tandai pesanan selesai?',
        'Pesanan #025 akan dipindahkan ke status Selesai.',
        'Tandai selesai',
        'riwayat',
    ],

    batal: [
        'Batalkan pesanan?',
        'Pesanan #025 akan dibatalkan dan tidak dihitung dalam laporan.',
        'Batalkan pesanan',
        'riwayat',
    ],

    bayar: [
        'Catat pembayaran',
        'Pilih metode pembayaran untuk pesanan #025 (Tunai, QRIS, atau Transfer), lalu simpan.',
        'Simpan pembayaran',
        'detail',
    ],
};


// ==========================================
// TAMPILAN DINAMIS
// ==========================================

const D = {
    konfirmasi: () => {
        const t = tot();

        const box =
            pay == 'Tunai'
                ? chips(['Uang pas', '50.000', '100.000'], '')
                    .replace(/<button class="chip /g, (m) => m) +
                  F('Uang diterima (Rp)', 'Contoh: 50.000', got, 'number') +
                  `
                    <div class="kv">
                        <span>Kembalian</span>
                        <b id="kb">
                            ${got >= t ? Rp(got - t) : '—'}
                        </b>
                    </div>
                  `
                : pay == 'QRIS'
                    ? `
                        <div class="qr"></div>
                        <p class="s ctr">
                            Pindai untuk membayar • QRIS Nara’s Kitchen
                        </p>
                      ` +
                      kv([
                          ['Nominal', Rp(t)],
                          ['Status', 'Menunggu pembayaran'],
                      ])
                    : kv([
                          ['Rekening', '0000 0000 00 (contoh)'],
                          ['Atas nama', "Nara's Kitchen"],
                          ['Nominal', Rp(t)],
                          ['Status', 'Menunggu transfer'],
                      ]);

        return pg(
            'kasir',
            0,
            'Konfirmasi Transaksi',
            'Pesanan #026 • Sumber: ' + source,
            '',
            grid(
                cd('Rincian pesanan', 'Periksa sebelum menyimpan.', itemsTb()),
                cd(
                    'Metode pembayaran',
                    'Pilih cara pelanggan membayar.',
                    `
                        <div class="chips">
                            ${['Tunai', 'QRIS', 'Transfer'].map((p) => `
                                <button class="chip ${p == pay ? 'on' : ''}" data-pay="${p}">
                                    ${p}
                                </button>
                            `).join('')}
                        </div>
                    ` +
                    box +
                    cd(
                        'Tercatat otomatis',
                        'Setelah disimpan, transaksi masuk ke riwayat dan laporan hari ini. Pastikan pembayaran sudah diterima.',
                        ''
                    )
                )
            ) +
            A(
                B('Kembali', 'kasir'),
                '<button class="bt p" data-go>Simpan Transaksi</button>'
            )
        );
    },

    pembeli: () => `
        <div class="pw">
            ${topbar}

            <div class="pb">
                <main>
                    <h1>Mau makan apa hari ini?</h1>
                    <p class="sub">
                        Pilih menu favoritmu, lalu kirim pesanan ke penjual.
                    </p>

                    ${chips(['Semua', 'Makanan', 'Minuman'], 'Semua')}

                    <div class="pgrid">
                        ${MENU.map((m) => `
                            <div class="pc ${m.habis ? 'out' : ''}">
                                <div class="photo">
                                    <img src="assets/${m.img}" alt="">
                                </div>

                                <h3>${m.name}</h3>
                                <p>${DESC[m.id]}</p>
                                <b class="price2">${Rp(m.price)}</b>

                                ${
                                    m.habis
                                        ? '<button class="add" disabled>Habis</button>'
                                        : m.qty
                                            ? `
                                                <div class="step">
                                                    <button data-id="${m.id}" data-d="-1">−</button>
                                                    <span>${m.qty}</span>
                                                    <button class="plus" data-id="${m.id}" data-d="1">+</button>
                                                </div>
                                              `
                                            : `
                                                <button class="add" data-id="${m.id}" data-d="1">
                                                    Tambah
                                                </button>
                                              `
                                }
                            </div>
                        `).join('')}
                    </div>
                </main>

                <aside class="cd cartp">
                    <h3>Pesananmu</h3>

                    <p class="s">
                        ${sel().length} menu dipilih •
                        ${sel().reduce((a, m) => a + m.qty, 0)} porsi
                    </p>

                    ${kv(sel().map((m) => [
                        m.name + '<br><small>' + m.qty + ' x ' + Rp(m.price) + '</small>',
                        Rp(m.qty * m.price),
                    ]))}

                    ${kv([['Total pembelian', Rp(tot())]])}

                    <p class="s">
                        Pesanan akan dikirim ke WhatsApp Nara's Kitchen.
                    </p>

                    ${
                        sel().length
                            ? '<a class="btn p" href="#pemesan">Lanjut</a>'
                            : '<button class="btn p" disabled>Lanjut</button>'
                    }
                </aside>
            </div>
        </div>
    `,

    pemesan: () => `
        <div class="pw">
            ${topbar}

            <div class="pb">
                <main>
                    <a class="lk" href="#pembeli">← Kembali ke menu</a>

                    <h1>Lengkapi Pesanan</h1>
                    <p class="sub">
                        Isi data singkat agar penjual bisa memproses pesananmu.
                    </p>

                    ${cd(
                        'Data pemesan',
                        'Kolom bertanda * wajib diisi.',
                        F('Nama *', 'Nama kamu', 'Budi') +
                        F('Nomor WhatsApp *', '08xx xxxx xxxx') +
                        '<div class="lbl">Cara pengambilan *</div>' +
                        chips(['Ambil di outlet', 'Antar ke lokasi'], via)
                            .replace(/<button class="chip/g, '<button data-via class="chip') +
                        '<p class="s">Pesanan siap sekitar 15–20 menit.</p>' +
                        TA('Catatan untuk penjual (opsional)', 'Contoh: Sambal dipisah.')
                    )}
                </main>

                <aside class="cd cartp">
                    <h3>Ringkasan pesanan</h3>

                    ${kv(sel().map((m) => [
                        m.name + '<br><small>' + m.qty + ' x ' + Rp(m.price) + '</small>',
                        Rp(m.qty * m.price),
                    ]))}

                    ${kv([
                        ['Jumlah item', sel().reduce((a, m) => a + m.qty, 0)],
                        ['Total pembelian', Rp(tot())],
                    ])}

                    <a class="btn p" href="#terkirim">Kirim Pesanan</a>
                </aside>
            </div>
        </div>
    `,

    terkirim: () => `
        <div class="pw">
            ${topbar}

            <div class="ctr">
                <div class="ok-c">✓</div>

                <h1>Pesanan terkirim!</h1>
                <p class="sub">
                    Pesananmu sudah diteruskan ke penjual.
                </p>

                ${cd(
                    '',
                    '',
                    kv([
                        ['Nomor pesanan', '#026'],
                        ['Nama pemesan', 'Budi'],
                        ['Pengambilan', via + ', 15–20 menit'],
                        ['Total pembelian', Rp(tot())],
                    ]) +
                    A('<a class="bt p" data-reset href="#pembeli">Pesan lagi</a>')
                )}
            </div>
        </div>
    `,

    detail: () => {
        document.getElementById('dI').innerHTML = itemsTb();
    },

    tersimpan: () => {
        document.getElementById('tS').innerHTML = cd(
            '',
            '',
            kv([
                ['Nomor pesanan', '#026'],
                ['Sumber pesanan', source],
                ['Metode pembayaran', 'Tunai'],
                ['Status pesanan', 'Diproses'],
                ['Total pembelian', Rp(tot())],
                ['Uang diterima', Rp(got)],
                ['Kembalian', Rp(Math.max(0, got - tot()))],
            ]) +
            A(
                B('Lihat detail pesanan', 'detail'),
                '<a class="bt p" data-reset href="#kasir">Pesanan baru</a>'
            )
        );
    },
};

// ==========================================
// MEMBUAT DAN MEMUAT HALAMAN
// ==========================================

['konfirmasi', 'pembeli', 'pemesan', 'terkirim'].forEach((k) => {
    S[k] = '';
});

function build() {
    Object.keys(S).forEach((id) => {
        if (document.getElementById(id)) return;

        const s = document.createElement('section');

        s.className = 'screen';
        s.id = id;
        s.innerHTML = S[id];

        document.body.insertBefore(
            s,
            document.querySelector('script:last-of-type')
        );
    });
}

function dyn(id) {
    cur = id;

    const f = D[id];

    if (!f) return;

    const el = document.getElementById(id);

    if (S[id] === '') {
        el.innerHTML = f();
    } else {
        f();
    }
}

// ==========================================
// EVENT LISTENER KLIK
// ==========================================

document.addEventListener('click', (e) => {
    const g = (s) => e.target.closest(s);
    let t;

    // Dialog konfirmasi
    if (t = g('[data-dlg]')) {
        const d = DLG[t.dataset.dlg];
        const o = document.createElement('div');

        o.className = 'ov';

        o.innerHTML = `
            <div class="dlg">
                <h2>${d[0]}</h2>
                <p class="sub">${d[1]}</p>

                ${A(
                    '<button class="bt" data-x>Batal</button>',
                    `<button class="bt p" data-x data-to="${d[3]}">${d[2]}</button>`
                )}
            </div>
        `;

        document.body.append(o);
        return;
    }

    // Menutup dialog
    if (t = g('[data-x]')) {
        document.querySelector('.ov').remove();

        if (t.dataset.to) {
            location.hash = t.dataset.to;
        }

        return;
    }

    // Memilih metode pembayaran
    if (t = g('[data-pay]')) {
        pay = t.dataset.pay;
        dyn(cur);
        return;
    }

    // Memilih cara pengambilan
    if (t = g('[data-via]')) {
        via = t.textContent;
        dyn(cur);
        return;
    }

    // Reset pesanan
    if (g('[data-reset]')) {
        MENU.forEach((m) => m.qty = 0);
        render();
        return;
    }

    // Pilihan nominal uang tunai
    if (t = g('.chips .chip')) {
        if (cur === 'konfirmasi' && !t.dataset.pay) {
            got = t.textContent === 'Uang pas'
                ? tot()
                : parseInt(t.textContent) * 1000;

            dyn(cur);
        }

        return;
    }

    // Menyimpan transaksi
    if (g('[data-go]')) {
        if (pay === 'Tunai' && got < tot()) {
            alert('Uang diterima kurang dari total pembelian.');
        } else {
            location.hash = pay === 'Tunai'
                ? 'tersimpan'
                : 'berhasil';
        }

        return;
    }

    // Memperbarui tampilan pembeli
    if (g('[data-id]') && cur === 'pembeli') {
        setTimeout(() => dyn('pembeli'), 0);
    }
});

// ==========================================
// EVENT LISTENER INPUT
// ==========================================

document.addEventListener('input', (e) => {
    if (cur === 'konfirmasi' && e.target.type === 'number') {
        got = +e.target.value || 0;

        document.getElementById('kb').textContent =
            got >= tot() ? Rp(got - tot()) : '—';
    }
});
