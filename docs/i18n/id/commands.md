<!-- description: Setiap perintah, flag, dan kunci config.yaml Delistd: mengirim permintaan penghapusan, memantau kotak masuk Anda, dan menjalankan antarmuka web lokal. -->

# Perintah & Konfigurasi

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Perintah

Setiap perintah kecuali `profile`, `add-broker`, dan `list-brokers` menerima `--profile <id>` global; abaikan jika hanya ada satu profil, dan wajib diisi begitu ada beberapa ([multi-profile.md](multi-profile.md)). `--config <path>` dan `--brokers <path>` juga global.

| Perintah | Fungsinya |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | Antarmuka web (yang dijalankan saat berkas biner diklik dua kali). `--listen` dan `--allowed-hosts` untuk container dan LAN ([docker.md](docker.md)) |
| `init` | Penyiapan konfigurasi interaktif |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Mengirim permintaan penghapusan; `--manual` menelusuri daftar agar Anda mengirim sendiri satu per satu |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | Membuat email, ke stdout atau satu `.eml` per broker |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Mencatat permintaan yang dikirim secara manual |
| `monitor [--days 7] [--watch] [--reclassify]` | Memindai kotak masuk untuk balasan; `--reclassify` menjalankan ulang pengklasifikasi pada setiap balasan yang tersimpan |
| `status [--limit 50]` / `pipeline` | Riwayat dan statistik; broker mana yang perlu ditindaklanjuti |
| `confirm` / `fill` | Mengklik tautan konfirmasi dari email broker; mengisi formulir opt-out dengan browser. `DELISTD_CHROME_URL=http://host:9222` terhubung ke Chrome yang sudah ada ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Laporan bukti untuk pengaduan ke DPA atau noyb |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Menyusun satu surat pengaduan GDPR Pasal 77 per pengendali yang melewati tenggat (atau yang disebutkan), dalam bahasa otoritas (24 bahasa; `--lang en` memaksa bahasa Inggris). Berkas teks, mode 0600; hanya untuk otoritas GDPR/UK GDPR |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | Daftar broker, tanpa broker yang hanya menangani negara selain negara profil Anda |
| `add-broker` | Menambahkan broker milik Anda sendiri |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | Mengoreksi catatan saat email terpental; menemukan dan menghapus alamat yang terpental |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | Pemeriksaan MX dan keaktifan situs web; `--fix` menghapus domain email yang mati |
| `validate-brokers [file]` | Pemeriksaan struktural (id, nama, wilayah, email, URL; kode keluar tidak nol jika ada masalah); tanpa argumen memeriksa kedua daftar bawaan |
| `update-brokers [--check]` | Mengambil daftar terbaru (bersyarat; menulis `~/.delistd/brokers.yaml`) |
| `auto [--once] [--every 6h]` | Siklus tanpa pengawasan: mengirim yang jatuh tempo untuk setiap profil, lalu memindai kotak masuk |
| `schedule install\|remove\|status` | Meminta launchd atau systemd menjalankan `auto --once` setiap 6 jam |
| `passphrase set\|clear` | Lapisan pengaman tambahan untuk kata sandi email yang tersimpan ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Profil bernama |
| `oauth login [--client-id ID] [--email ADDRESS]` | Masuk ke Outlook.com dengan kode perangkat dan menyimpannya sebagai akun pengirim dan kotak masuk ([outlook.md](outlook.md)); memerlukan konfigurasi yang sudah ada. Memakai aplikasi Microsoft bersama milik Delistd kecuali `--client-id`, `client_id` di konfigurasi, atau `DELISTD_OAUTH_CLIENT_ID` menentukan lain |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | Server MCP lokal lewat stdio (eksperimental); menyetujui atau mendaftar batch agen ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | Untuk maintainer: menulis data yang menjadi dasar halaman panduan di situs web |

**Daftar broker.** Daftar ini tertanam dalam berkas biner. Untuk `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint`, dan `serve`, urutannya: `--brokers <path>`, lalu `options.broker_file`, lalu `options.broker_list: verified` (daftar lebih kecil yang bersumber dari registri, `data/brokers-verified.yaml`), lalu `~/.delistd/brokers.yaml` (dari `update-brokers`), lalu daftar lengkap yang tertanam. `send --list full|verified` menimpa `options.broker_list` untuk satu kali jalan. Perintah lain (`audit-brokers`, `guides`, `list-brokers`) selalu memakai daftar lengkap. `add-broker` dan `cleanup-bounces` mengubah `./data/brokers.yaml` di checkout kode sumber (atau berkas `--brokers`); salinan yang terpasang menulis entri Anda sendiri ke `~/.delistd/brokers.local.yaml`, digabungkan di atas daftar mana pun yang sedang dipakai (id sama: milik Anda yang menang) dan tidak pernah disentuh oleh `update-brokers`. `cleanup-bounces --remove` pada salinan terpasang (dan Hapus di antarmuka web) hanya mencatat alamat yang terpental, di `~/.delistd/dead-emails.yaml`: broker mana pun yang email saat ini ada di sana dimuat dengan email dikosongkan dan catatan bertanggal, sementara sisa entrinya terus mengikuti pembaruan daftar; jika daftar berikutnya memberi broker itu alamat baru, alamat baru yang dipakai. Versi lama menyalin seluruh entri yang sudah dikosongkan ke `brokers.local.yaml`; saat daftar dimuat, salinan yang tidak diubah itu diubah menjadi entri `dead-emails.yaml` dan apa pun yang Anda ubah dibiarkan.

**Flag pemilihan.** `--region` dan `--category` dapat diulang atau menerima koma pada `send`, `draft`, `mark-sent`, `list-brokers`, dan `audit-brokers` (nilai di dalam satu flag bersifat ATAU, antar flag bersifat DAN); `send` juga menerima `--broker` dan `--exclude`. `--status eligible` (default) berarti belum pernah dikirim, gagal, atau keberhasilan terakhir sedikitnya 25 hari lalu.

**Otomatisasi.** `auto --once` menjalankan satu siklus; tanpanya, `auto` berulang setiap `--every` (minimum 1 jam) di latar depan dan menolak mulai selama job OS terpasang. `schedule install` menulis agen launchd (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, keluaran di `auto.log` di samping konfigurasi) atau timer pengguna systemd (`delistd-auto.timer`, keluaran di journal) yang menjalankan `auto --once --config <abs path>` pada pukul 00:07, 06:07, 12:07, dan 18:07; slot yang terlewat dijalankan saat komputer bangun. Frekuensinya setiap 6 jam, bukan harian, karena `daily_send_limit` adalah jendela bergulir 24 jam: proses tepat 24 jam kemudian akan mendapati batasnya masih terpakai habis. Semua mode berbagi `auto.lock` di direktori konfigurasi, sehingga siklus tidak pernah tumpang tindih, dan menulis hasil terakhir ke `auto-state.json` (ditampilkan oleh `schedule status`).

Kartu Pengaturan → Otomatisasi di antarmuka web melakukan hal yang sama tanpa terminal: memasang atau menghapus job OS, mengaktifkan penjadwal dalam aplikasi (`schedule.enabled`: selama `serve` terbuka, ia menjalankan `auto --once` sebagai proses anak setiap 6 jam), atau menjalankan siklus sekarang. Kartu ini mencakup setiap profil. “Kirim ke Semua” menolak selama siklus memegang kunci, dan job yang dijeda oleh batas harian lalu dilanjutkan saat startup melewati broker yang sudah dikirimi sejak dijeda.

**Padanan di antarmuka web.** `export` adalah Riwayat → Ekspor bukti; `complaint` adalah Riwayat → Surat pengaduan (berkas .zip, aturan bahasa sama); `mark-bounced` adalah tautan “terpental?” di samping status Terkirim pada Broker; `update-brokers` adalah Pengaturan → Daftar Broker (sekaligus memuat ulang daftar server yang berjalan); `add-broker` adalah Broker → + Tambah broker. Pemeliharaan daftar bersama (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) dan otomatisasi browser (`fill`, `confirm`) tetap hanya lewat CLI. Pemetaan lengkapnya: [ui-cli-parity.md](ui-cli-parity.md).

## Konfigurasi

`delistd mcp` berbagi konfigurasi, daftar broker, profil, dan riwayat dengan antarmuka web; batch baru dimulai setelah Anda menyetujuinya ([mcp.md](mcp.md)). Fitur ini eksperimental dan di luar kontrak stabilitas ([stability.md](stability.md)).

Konfigurasi pengguna disimpan di `~/.delistd/config.yaml` (lihat `config.example.yaml` untuk skema lengkap). Bagian-bagian utama:

- `profiles`: satu entri per orang: `id` (stabil, tersimpan di riwayat, `default` untuk yang dibuat `delistd init`) + nama/alamat/email + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones` untuk menjaring data yang diindeks atas identitas lama (dapat diubah di `delistd init` / `delistd profile edit` dan di formulir profil web, satu per baris). Setiap entri dapat menetapkan `mail.email`/`mail.inbox` sendiri untuk mengirim/memantau lewat akun khusus alih-alih blok bersama di bawah; lihat [multi-profile.md](multi-profile.md). `passphrase_protected` (tingkat atas) diatur oleh `delistd passphrase set` dan menandai kata sandi email sebagai dilindungi frasa sandi. `country` adalah kode ISO 3166-1 alpha-2 (`init` dan formulir web menerima nama dan menyimpan kodenya). Konfigurasi 1.x (blok `profile:` tingkat atas, negara teks bebas, `email.provider`) dimigrasikan saat pertama kali dimuat dan aslinya disimpan dengan kata sandi dikosongkan
- `email`: `from` + `smtp` (`host`, `port`, `username`, `password`). TLS aktif secara default: port 465 = TLS implisit, port lain = STARTTLS wajib; `use_tls: false` hanya diterima tanpa username (relay lokal). Host loopback (Proton Mail Bridge) melewati verifikasi sertifikat. `provider:` bersifat opsional (hanya `smtp` yang diterima). Preset penyiapan ada di `internal/config/providers.go`
- `options`: `template` (`gdpr`/`ccpa`/`generic`, atau `custom` untuk memakai teks `custom_template` Anda sendiri: templat Go dengan kolom bawaan, baris pertama opsional `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (path ke daftar Anda sendiri), `regions`, `excluded_brokers`, `excluded_categories` (lewati setiap broker dalam suatu kategori, mis. `requires-id`), `send_mode` (`manual` = Delistd tidak pernah mengirim; render dengan `draft` / `send --manual`, catat dengan `mark-sent`; blok `email:` tidak diperlukan)
- `email.smtp` / `inbox` juga menerima `auth: oauth2` dan `client_id` untuk Outlook.com, yang ditulis oleh `delistd oauth login` (refresh token disimpan, terenkripsi, di `password`). Lihat [outlook.md](outlook.md)
- `inbox`: pengaturan IMAP (`provider` = id preset yang mengisi `server`/`port`, atau atur langsung; 993 = TLS, port lain = STARTTLS), untuk `monitor`/`pipeline`/pemindaian kotak masuk di antarmuka web. Dibagikan secara default ke setiap profil yang tidak menetapkan override `mail.inbox` sendiri (lihat [multi-profile.md](multi-profile.md#shared-inbox)); `monitor` memindai setiap kotak masuk yang berbeda dalam satu kali jalan, sedangkan pemindaian/pemindaian ulang di antarmuka web hanya untuk kotak masuk milik profil aktif
- `pipeline`: pengaturan otomatisasi browser untuk `fill`
- `schedule`: `enabled: true` membuat `delistd serve` yang sedang berjalan menjalankan siklus otomatis setiap 6 jam (cadangan dalam aplikasi saat job OS dari `schedule install` belum disiapkan; diabaikan selama job itu terpasang). Dapat diatur juga dari kartu Pengaturan → Otomatisasi di antarmuka web
