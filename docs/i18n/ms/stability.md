<!-- description: Apa yang dijanjikan pengversian semantik Delistd dalam 1.x: konfigurasi, CLI, data dan permukaan API yang tidak akan rosak antara keluaran minor. -->

# Kestabilan dan pengversian

Delistd mengikut [pengversian semantik](https://semver.org/). Perubahan yang boleh merosakkan persediaan yang berfungsi memerlukan versi major baharu; ciri baharu datang dalam versi minor, dan pembetulan serta kemas kini senarai broker dalam versi patch.

Halaman ini mentakrifkan apa yang dikira sebagai "persediaan yang berfungsi".

## Stabil: tidak akan rosak dalam satu versi major

- **`config.yaml`**: setiap kunci dalam skema di [configuration.md](configuration.md#every-key) dan [commands.md](commands.md#configuration), termasuk `social.*`, `inbox.account_replies` dan `options.no_local_law`. Konfigurasi yang berfungsi pada 3.0 terus dimuatkan dan berkelakuan sama pada setiap 3.x. Kunci baharu adalah pilihan dan lalai kepada kelakuan lama. Format lama masih dimuatkan dan ditulis semula dalam bentuk semasa pada simpanan seterusnya:
  - format 1.x dimigrasikan pada pemuatan pertama (yang asal disimpan sebagai `config.yaml.1x.bak`): blok `profile:` peringkat atas pra-0.11 menjadi `profiles: [{id: default}]`, dan `country` teks bebas menjadi kod ISO
  - `email.provider` tidak lagi dibaca; ia gugur pada simpanan seterusnya
  - `smtp.use_tls` boleh ditetapkan secara eksplisit
  - kunci yang telah dialih keluar seperti `pipeline.auto_confirm` diabaikan
- **Perintah dan bendera CLI** yang dipaparkan oleh `delistd --help` dan `delistd <command> --help`:
  - Nama, hujah dan maksud kekal sama.
  - Kod keluar: 0 bermaksud berjaya dan bukan sifar bermaksud gagal. Dua bendera menggunakannya dengan sengaja: `update-brokers --check` keluar dengan 1 apabila kemas kini tersedia, dan `audit-brokers --fail-on-dead` keluar dengan bukan sifar apabila broker mati. `fill` dan `confirm` keluar dengan bukan sifar apabila setiap item dalam satu larian gagal, dan `update-brokers` keluar dengan bukan sifar apabila ia menolak senarai yang menukar lebih 20% alamat e-mel (`--force` menerapkannya).
  - Bendera yang disingkirkan terus berfungsi, dengan amaran penamatan, sehingga versi major seterusnya. (`monitor --once` disingkirkan dalam 1.x dan dialih keluar dalam 2.0; `auto --once` ialah bendera lain yang masih digunakan.)
- **`history.db`**: peningkatan berhijrah secara automatik pada larian pertama tanpa langkah manual. Menurunkan ke versi lebih lama selepas peningkatan tidak disokong.
- **Format `brokers.yaml`** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes`, serta `countries` dan `language` pilihan): `update-brokers` pada mana-mana keluaran 3.x mengambil senarai semasa daripada `main`, jadi format hanya boleh menambah medan pilihan. Senarai `options.broker_file` anda sendiri kekal sah.
- Nama medan **`delistd export --format json`**: medan boleh ditambah, tidak pernah dinamakan semula atau dialih keluar. Alat yang memproses laporan bukti boleh bergantung padanya. 1.3 menambah `pipeline_set_by` dan respons serta nilai saluran paip `no_data_held`; pengguna harus mengabaikan nilai yang tidak mereka kenali.

## Tidak dilindungi: boleh berubah dalam mana-mana keluaran

- UI web: halamannya, laluan, titik akhir HTMX dan reka letak. Ia antara muka setempat, bukan API.
- Output CLI yang boleh dibaca manusia: jadual, emoji dan perkataan. Gunakan `export --format json` untuk apa-apa yang dibaca mesin.
- Perkataan surat permintaan penyingkiran dan aduan serta terjemahannya, dan teks terjemahan UI web. Ia ditambah baik apabila balasan broker mengajar kami apa yang berkesan.
- `delistd mcp` (pelayan MCP, nama dan hujah alatnya, dan subperintah `approve`/`pending`nya). Ia eksperimen dan di luar kontrak kestabilan sehingga ia dinaikkan taraf di sini.
- Kandungan senarai broker, `data/social.yaml` (senarai semak pemadaman akaun), `data/authorities.yaml` dan pratetap pembekal mel dalam persediaan. Pratetap hanya mengisi medan terlebih dahulu, jadi pratetap yang berubah tidak pernah mengubah konfigurasi yang disimpan.
- Perintah tersembunyi, seperti `guides`, penjana halaman laman web projek.
- Pakej Go di bawah `internal/`. Delistd ialah program, bukan perpustakaan.

## Penamaan semula Eraser → Delistd

Projek ini dinamakan semula daripada Eraser kepada Delistd dalam 2.3. Setiap nama lama terus berfungsi sepanjang 2.x. 3.0 mengalih keluar perintah `eraser`, pemboleh ubah persekitaran `ERASER_*` dan teg imej `ghcr.io/drumandbytes/eraser`; [upgrading-to-3.0.md](upgrading-to-3.0.md) menyenaraikan apa yang perlu diubah. Dua ubah hala kekal: `eraser.drumandbytes.dev` ke `delistd.dev` (laluan dikekalkan) dan cask Homebrew `eraser`, yang dinamakan semula oleh tap kepada `delistd`.

Laluan modul Go lama `github.com/drumandbytes/eraser/cmd/eraser@latest` tidak pernah berfungsi untuk 2.x (Go mengabaikan teg v2+ tanpa akhiran modul `/v2`) dan di bawah laluan lama ia secara senyap memasang v1.8.0. Gunakan `@main`, Homebrew, Docker atau muat turun keluaran. Tiada ubah hala untuk laluan modul Go.

Apa yang berubah nama dan cara persediaan sedia ada dibawa ke hadapan terdapat dalam [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
