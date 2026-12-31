<!-- description: Apa yang dijanjikan semantic versioning Delistd di 1.x: konfigurasi, CLI, data, dan permukaan API yang tidak akan rusak di antara rilis minor. -->

# Stabilitas dan pemberian versi

Delistd mengikuti [semantic versioning](https://semver.org/). Perubahan yang dapat merusak penyiapan yang berfungsi memerlukan versi mayor baru; fitur baru hadir di versi minor, dan perbaikan serta pembaruan daftar broker di versi patch.

Halaman ini mendefinisikan apa yang dimaksud dengan “penyiapan yang berfungsi”.

## Stabil: tidak akan rusak dalam satu versi mayor

- **`config.yaml`**: setiap kunci dalam skema di [configuration.md](configuration.md#every-key) dan [commands.md](commands.md#configuration), termasuk `social.*`, `inbox.account_replies`, dan `options.no_local_law`. Konfigurasi yang berfungsi di 3.0 tetap dimuat dan berperilaku sama di setiap 3.x. Kunci baru bersifat opsional dan nilai bawaannya mengikuti perilaku lama; `inbox.auth_server_id` adalah salah satu kunci tambahan semacam itu. Format lama tetap dimuat dan ditulis ulang dalam bentuk saat ini pada penyimpanan berikutnya:
  - Format 1.x dimigrasikan saat pertama kali dimuat (aslinya disimpan sebagai `config.yaml.1x.bak`): blok `profile:` tingkat atas sebelum 0.11 menjadi `profiles: [{id: default}]`, dan `country` teks bebas menjadi kode ISO
  - `email.provider` tidak lagi dibaca; ia hilang pada penyimpanan berikutnya
  - `smtp.use_tls` dapat diatur secara eksplisit
  - `options.english_copy` (daftar opsional, aditif): kosong atau tidak ada mempertahankan surat lama yang hanya berteks lokal
  - kunci yang dihapus seperti `pipeline.auto_confirm` diabaikan
- **Perintah dan flag CLI** yang ditampilkan oleh `delistd --help` dan `delistd <command> --help`:
  - Nama, argumen, dan maknanya tetap sama.
  - Kode keluar: 0 berarti berhasil dan bukan nol berarti gagal. Dua flag memakainya dengan sengaja: `delistd update --check` keluar dengan 1 ketika ada pembaruan, dan `audit-brokers --fail-on-dead` keluar dengan nilai bukan nol ketika ada broker yang mati. `fill` dan `confirm` keluar dengan nilai bukan nol bila setiap item dalam satu proses gagal, dan `delistd update` keluar dengan nilai bukan nol bila menolak daftar yang lebih dari 20% entrinya mengubah email, `opt_out_url`, domain situs web, atau id (`--force` menerapkannya).
  - Flag yang dipensiunkan tetap berfungsi, dengan peringatan deprekasi, sampai versi mayor berikutnya. (`monitor --once` dipensiunkan di 1.x dan dihapus di 2.0; `auto --once` adalah flag lain yang masih berlaku.)
- **`history.db`**: peningkatan versi bermigrasi otomatis saat pertama kali dijalankan tanpa langkah manual. Kolom hanya ditambahkan; `broker_responses.reviewed`, `broker_responses.unverified`, dan `removal_requests.minimal` (0 untuk baris sebelum kolom itu ada) adalah tambahan semacam itu. Menurunkan ke versi lama setelah peningkatan tidak didukung.
- **Format `brokers.yaml`** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes`, serta `countries`, `language` dan `search_url` yang opsional): `delistd update` pada rilis 3.x mana pun mengambil daftar terkini dari `main`, jadi formatnya hanya boleh bertambah kolom opsional. Sebuah `id` cocok dengan `[A-Za-z0-9][A-Za-z0-9._-]*` (yang dikirim bersama Delistd huruf kecil); nama berkas draf dan tangkapan layar untuk id dengan huruf kapital adalah id berhuruf kecil ditambah hash pendek. Daftar `options.broker_file` milik Anda sendiri tetap valid.
- **Nama kolom `delistd export --format json`**: kolom dapat ditambahkan, tidak pernah diganti nama atau dihapus. Alat yang memproses laporan bukti dapat mengandalkannya. Versi 1.3 menambahkan `pipeline_set_by` serta respons dan nilai alur `no_data_held`; setiap permintaan membawa `minimal` (apakah surat dikirim dengan `minimal_details`; false untuk baris lama); konsumen sebaiknya mengabaikan nilai yang tidak mereka kenal.

## Tidak tercakup: dapat berubah di rilis mana pun

- Antarmuka web: halaman, rute, endpoint HTMX, dan tata letaknya. Ini antarmuka lokal, bukan API.
- Keluaran CLI yang dapat dibaca manusia: tabel, emoji, dan redaksi. Gunakan `export --format json` untuk apa pun yang dibaca mesin.
- Redaksi surat permintaan penghapusan dan surat pengaduan beserta terjemahannya, serta teks antarmuka web yang diterjemahkan. Redaksi ini terus diperbaiki seiring balasan broker menunjukkan apa yang berhasil.
- `delistd mcp` (server MCP, nama dan argumen alatnya, serta subperintah `approve`/`pending`). Fitur ini eksperimental dan di luar kontrak stabilitas sampai dipromosikan ke sini.
- Isi daftar broker, `data/social.yaml` (daftar periksa penghapusan akun), `data/authorities.yaml`, dan preset penyedia email pada penyiapan. Preset hanya mengisi kolom di awal, jadi preset yang berubah tidak pernah mengubah konfigurasi yang tersimpan.
- Perintah tersembunyi, seperti `guides`, generator halaman situs web proyek.
- Paket Go di bawah `internal/`. Delistd adalah program, bukan pustaka.

## Akan dihapus di Delistd 4.0

Hal-hal ini masih berfungsi di 3.x. Delistd menampilkan catatan untuk masing-masing, dan hanya jika berlaku pada penyiapan Anda (halaman Pengaturan juga menampilkan yang pertama dan ketiga). Penyiapan yang sudah terkini tidak melihat apa pun.

- **`global` di samping wilayah lain** dalam `options.regions` atau `--region`, misalnya `[eu, global]`. Saat ini `global` membuat daftar cocok dengan semua broker. Di 4.0 hal itu tidak lagi berlaku, sehingga `[eu, global]` berperilaku seperti `[eu]`. `[global]` saja hanya memilih broker global. Hapus `global` jika Anda hanya bermaksud EU; broker global sudah disertakan untuk setiap pengaturan wilayah, dan daftar kosong tetap berarti semua orang.
- **File konfigurasi 1.x dan nama lama Eraser.** 4.0 tidak lagi mengonversi `config.yaml` 1.x (setiap pemuatan 3.x sudah melakukannya dan menyimpan `config.yaml.1x.bak`), tidak lagi membaca kata sandi email yang disegel dengan kunci lama `eraser/config-secret/v1`, dan tidak lagi mendeteksi jadwal OS yang dipasang dengan nama Eraser. Pemuatan 3.x menyimpan ulang kata sandi semacam itu dengan kunci saat ini secara otomatis; jika tidak bisa (konfigurasi hanya-baca atau dilindungi frasa sandi), masukkan ulang kata sandi di Pengaturan atau dengan `delistd init`. Ganti jadwal lama dengan `delistd schedule install`.
- **Direktori data `~/.eraser`.** 4.0 hanya mencari di `~/.delistd`. Jika catatan menyebutkan data Anda ada di `~/.eraser`, jalankan `mv ~/.eraser ~/.delistd`.
- **Nama perintah lama.** `update-brokers` → `update`, `list-brokers` → `brokers list`, `add-broker` → `brokers add`, `mark-bounced` → `bounces mark`, `cleanup-bounces` → `bounces clear`, `status` → `pipeline` / `pipeline requests`. Nama lama melakukan hal yang sama sampai 4.0 menghapusnya; ubahlah di skrip Anda. `audit-brokers` dan `validate-brokers` tidak dihapus: keduanya hanya tidak lagi ditampilkan di `--help`.

## Perubahan nama Eraser → Delistd

Proyek ini diganti namanya dari Eraser menjadi Delistd di 2.3. Setiap nama lama tetap berfungsi sepanjang 2.x. Versi 3.0 menghapus perintah `eraser`, variabel lingkungan `ERASER_*`, dan tag image `ghcr.io/drumandbytes/eraser`; [upgrading-to-3.0.md](upgrading-to-3.0.md) mencantumkan apa yang perlu diubah. Dua pengalihan tetap ada: `eraser.drumandbytes.dev` ke `delistd.dev` (path dipertahankan) dan cask Homebrew `eraser`, yang diganti namanya oleh tap menjadi `delistd`.

Path modul Go lama `github.com/drumandbytes/eraser/cmd/eraser@latest` tidak pernah berfungsi untuk 2.x (Go mengabaikan tag v2+ tanpa akhiran modul `/v2`) dan di bawah path lama itu ia diam-diam memasang v1.8.0. Gunakan `@main`, Homebrew, Docker, atau unduhan rilis. Tidak ada pengalihan untuk path modul Go.

Apa yang berubah namanya dan bagaimana penyiapan yang ada beralih ada di [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
