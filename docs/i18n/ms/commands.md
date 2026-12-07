<!-- description: Setiap perintah, bendera dan kunci config.yaml Delistd: menghantar permintaan penyingkiran, memantau peti masuk anda, dan menjalankan UI web setempat. -->

# Perintah & Konfigurasi

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Perintah

Setiap perintah kecuali `profile`, `add-broker` dan `list-brokers` menerima `--profile <id>` global; ketepikannya jika hanya ada satu profil, dan ia diwajibkan apabila ada beberapa ([multi-profile.md](multi-profile.md)). `--config <path>` dan `--brokers <path>` juga global.

| Perintah | Fungsinya |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | UI web (apa yang dijalankan apabila fail binari diklik dua kali). `--listen` dan `--allowed-hosts` untuk kontena dan LAN ([docker.md](docker.md)) |
| `init` | Persediaan konfigurasi interaktif |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Hantar permintaan penyingkiran; `--manual` menelusuri senarai supaya anda menghantar setiap satu sendiri |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | Jana e-mel, ke stdout atau satu `.eml` bagi setiap broker |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Rekodkan permintaan yang dihantar secara manual |
| `monitor [--days 7] [--watch] [--reclassify]` | Imbas peti masuk untuk balasan; `--reclassify` menjalankan semula pengelas ke atas setiap balasan yang disimpan |
| `status [--limit 50]` / `pipeline` | Sejarah dan statistik; broker mana yang memerlukan susulan |
| `confirm` / `fill` | Klik pautan pengesahan daripada e-mel broker; isi borang penyahaktifan dengan pelayar. `DELISTD_CHROME_URL=http://host:9222` bersambung ke Chrome sedia ada ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Laporan bukti untuk aduan DPA atau noyb |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Draf satu aduan GDPR Art. 77 bagi setiap pengawal yang melepasi tarikh akhir (atau yang dinamakan), dalam bahasa pihak berkuasa (24 bahasa; `--lang en` memaksa bahasa Inggeris). Fail teks, mod 0600; hanya pihak berkuasa GDPR/UK GDPR |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | Senarai broker, tolak broker yang hanya mengendalikan negara lain selain negara profil anda |
| `add-broker` | Tambah broker anda sendiri |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | Betulkan rekod apabila e-mel melantun balik; cari dan kosongkan alamat yang melantun balik |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | Semakan MX dan kehidupan laman web; `--fix` mengosongkan domain e-mel yang mati |
| `validate-brokers [file]` | Semakan struktur (id, nama, wilayah, e-mel, URL; keluar dengan kod bukan sifar jika ada masalah); tanpa hujah, kedua-dua senarai terbina dalam disemak |
| `update-brokers [--check]` | Ambil senarai terkini (bersyarat; menulis `~/.delistd/brokers.yaml`) |
| `auto [--once] [--every 6h]` | Kitaran tanpa pengawasan: hantar apa yang perlu bagi setiap profil, kemudian imbas peti masuk |
| `schedule install\|remove\|status` | Minta launchd atau systemd menjalankan `auto --once` setiap 6 jam |
| `passphrase set\|clear` | Lapisan tambahan untuk kata laluan e-mel yang disimpan ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Profil bernama |
| `oauth login [--client-id ID] [--email ADDRESS]` | Log masuk ke Outlook.com dengan kod peranti dan simpan sebagai akaun penghantaran dan peti masuk ([outlook.md](outlook.md)); memerlukan konfigurasi sedia ada. Menggunakan aplikasi Microsoft kongsi Delistd melainkan `--client-id`, `client_id` konfigurasi atau `DELISTD_OAUTH_CLIENT_ID` menyatakan sebaliknya |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | Pelayan MCP setempat melalui stdio (eksperimen); luluskan atau senaraikan kumpulan ejen ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | Penyelenggara: tulis data yang digunakan laman web untuk membina halaman panduannya |

**Senarai broker.** Ia tertanam dalam binari. Bagi `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint` dan `serve`, urutannya ialah: `--brokers <path>`, kemudian `options.broker_file`, kemudian `options.broker_list: verified` (senarai lebih kecil yang bersumberkan pendaftaran, `data/brokers-verified.yaml`), kemudian `~/.delistd/brokers.yaml` (daripada `update-brokers`), kemudian senarai penuh yang tertanam. `send --list full|verified` mengatasi `options.broker_list` untuk satu larian. Perintah lain (`audit-brokers`, `guides`, `list-brokers`) sentiasa menggunakan senarai penuh. `add-broker` dan `cleanup-bounces` menyunting `./data/brokers.yaml` dalam checkout sumber (atau fail `--brokers`); salinan yang dipasang menulis entri anda sendiri ke `~/.delistd/brokers.local.yaml`, digabungkan ke atas mana-mana senarai yang digunakan (id sama: milik anda menang) dan tidak pernah disentuh oleh `update-brokers`. `cleanup-bounces --remove` yang dipasang (dan Clear dalam UI web) hanya merekodkan alamat yang melantun balik, dalam `~/.delistd/dead-emails.yaml`: mana-mana broker yang e-mel semasanya tersenarai di situ dimuatkan dengan e-mel dikosongkan dan nota bertarikh, dan selebihnya entri terus mengikut kemas kini senarai; jika senarai kemudian memberi broker itu alamat baharu, alamat baharu itu digunakan. Versi lama menyalin keseluruhan entri yang dikosongkan ke dalam `brokers.local.yaml`; memuatkan senarai menukar salinan yang tidak disentuh itu menjadi entri `dead-emails.yaml` dan membiarkan apa-apa yang anda sunting.

**Bendera pemilihan.** `--region` dan `--category` boleh diulang atau menerima koma pada `send`, `draft`, `mark-sent`, `list-brokers` dan `audit-brokers` (nilai ATAU dalam satu bendera, DAN merentas bendera); `send` juga menerima `--broker` dan `--exclude`. `--status eligible` (lalai) bermaksud tidak pernah dihantar, gagal, atau kejayaan terakhir sekurang-kurangnya 25 hari lalu.

**Automasi.** `auto --once` menjalankan satu kitaran; tanpanya, `auto` berulang setiap `--every` (minimum 1j) di latar depan dan enggan bermula selagi tugas OS dipasang. `schedule install` menulis ejen launchd (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, output dalam `auto.log` di sebelah konfigurasi) atau pemasa pengguna systemd (`delistd-auto.timer`, output dalam jurnal) yang menjalankan `auto --once --config <abs path>` pada 00:07, 06:07, 12:07 dan 18:07; slot yang terlepas dijalankan semasa bangun. Ia setiap 6 jam, bukan harian, kerana `daily_send_limit` ialah tetingkap 24j bergolek: larian tepat 24j kemudian akan mendapati had masih habis digunakan. Semua mod berkongsi `auto.lock` dalam direktori konfigurasi, jadi kitaran tidak pernah bertindih, dan menulis hasil terakhir ke `auto-state.json` (dipaparkan oleh `schedule status`).

Kad Tetapan → Automasi UI web melakukan perkara yang sama tanpa terminal: pasang atau alih keluar tugas OS, hidupkan penjadual dalam aplikasi (`schedule.enabled`: semasa `serve` dibuka ia menjalankan `auto --once` sebagai proses anak setiap 6 jam), atau jalankan kitaran sekarang. Ia meliputi setiap profil. "Hantar kepada Semua" enggan berjalan semasa kitaran memegang kunci, dan tugas yang dijeda oleh had harian dan disambung semula semasa permulaan melangkau broker yang dihantar sejak ia dijeda.

**Setara UI web.** `export` ialah Sejarah → Eksport bukti; `complaint` ialah Sejarah → Surat aduan (fail .zip, peraturan bahasa yang sama); `mark-bounced` ialah pautan "melantun balik?" di sebelah status Dihantar pada Broker; `update-brokers` ialah Tetapan → Senarai Broker (ia juga memuat semula senarai pelayan yang sedang berjalan); `add-broker` ialah Broker → + Tambah broker. Penyelenggaraan senarai kongsi (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) dan automasi pelayar (`fill`, `confirm`) kekal CLI sahaja. Pemetaan penuh: [ui-cli-parity.md](ui-cli-parity.md).

## Konfigurasi

`delistd mcp` berkongsi konfigurasi, senarai broker, profil dan sejarah UI web; kumpulan hanya bermula selepas anda meluluskannya ([mcp.md](mcp.md)). Ia eksperimen dan di luar kontrak kestabilan ([stability.md](stability.md)).

Konfigurasi pengguna disimpan di `~/.delistd/config.yaml` (lihat `config.example.yaml` untuk skema penuh). Bahagian utama:

- `profiles`: satu entri bagi setiap orang: `id` (stabil, disimpan dalam sejarah, `default` bagi yang dicipta `delistd init`) + nama/alamat/e-mel + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones` untuk menangkap rekod yang diindeks di bawah identiti lama (boleh disunting dalam `delistd init` / `delistd profile edit` dan pada borang profil web, satu setiap baris). Setiap entri boleh menetapkan `mail.email`/`mail.inbox` sendiri untuk menghantar/memantau melalui akaun khusus sebagai ganti blok kongsi di bawah; lihat [multi-profile.md](multi-profile.md). `passphrase_protected` (peringkat atas) ditetapkan oleh `delistd passphrase set` dan menandakan kata laluan e-mel dilindungi frasa laluan. `country` ialah kod ISO 3166-1 alpha-2 (`init` dan borang web menerima nama dan menyimpan kod). Konfigurasi 1.x (blok `profile:` peringkat atas, negara teks bebas, `email.provider`) dimigrasikan pada pemuatan pertama dan yang asal disimpan dengan kata laluan dikosongkan
- `email`: `from` + `smtp` (`host`, `port`, `username`, `password`). TLS dihidupkan secara lalai: port 465 = TLS tersirat, port lain = STARTTLS wajib; `use_tls: false` hanya diterima tanpa nama pengguna (geganti setempat). Hos loopback (Proton Mail Bridge) melangkau pengesahan sijil. `provider:` adalah pilihan (hanya `smtp` diterima). Pratetap persediaan terdapat dalam `internal/config/providers.go`
- `options`: `template` (`gdpr`/`ccpa`/`generic`, atau `custom` untuk menggunakan teks `custom_template` anda sendiri: templat Go dengan medan terbina dalam, baris pertama pilihan `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (laluan ke senarai anda sendiri), `regions`, `excluded_brokers`, `excluded_categories` (langkau setiap broker dalam kategori, cth. `requires-id`), `send_mode` (`manual` = Delistd tidak pernah menghantar; jana dengan `draft` / `send --manual`, rekod dengan `mark-sent`; tiada blok `email:` diperlukan)
- `email.smtp` / `inbox` juga menerima `auth: oauth2` dan `client_id` untuk Outlook.com, ditulis oleh `delistd oauth login` (token muat semula disimpan, disulitkan, dalam `password`). Lihat [outlook.md](outlook.md)
- `inbox`: tetapan IMAP (`provider` = id pratetap yang mengisi `server`/`port`, atau tetapkan terus; 993 = TLS, port lain = STARTTLS), untuk `monitor`/`pipeline`/imbasan peti masuk UI web. Dikongsi secara lalai merentas setiap profil yang tidak menetapkan penggantian `mail.inbox` sendiri (lihat [multi-profile.md](multi-profile.md#shared-inbox)); `monitor` mengimbas setiap peti masuk berbeza dalam satu larian, imbasan/imbas semula UI web hanya peti masuk milik profil aktif
- `pipeline`: tetapan automasi pelayar untuk `fill`
- `schedule`: `enabled: true` menjadikan `delistd serve` yang sedang berjalan menjalankan kitaran automatik setiap 6 jam (sandaran dalam aplikasi apabila tugas OS daripada `schedule install` tidak disediakan; diabaikan semasa ia ada). Ditetapkan juga daripada kad Tetapan → Automasi UI web
