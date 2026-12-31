<!-- description: Apa yang dijanjikan pengversian semantik Delistd dalam 1.x: konfigurasi, CLI, data dan permukaan API yang tidak akan rosak antara keluaran minor. -->

# Kestabilan dan pengversian

Delistd mengikut [pengversian semantik](https://semver.org/). Perubahan yang boleh merosakkan persediaan yang berfungsi memerlukan versi major baharu; ciri baharu datang dalam versi minor, dan pembetulan serta kemas kini senarai broker dalam versi patch.

Halaman ini mentakrifkan apa yang dikira sebagai "persediaan yang berfungsi".

## Stabil: tidak akan rosak dalam satu versi major

- **`config.yaml`**: setiap kunci dalam skema di [configuration.md](configuration.md#every-key) dan [commands.md](commands.md#configuration), termasuk `social.*`, `inbox.account_replies` dan `options.no_local_law`. Konfigurasi yang berfungsi pada 3.0 terus dimuatkan dan berkelakuan sama pada setiap 3.x. Kunci baharu adalah pilihan dan lalai kepada kelakuan lama; `inbox.auth_server_id` ialah satu kunci tambahan sedemikian. Format lama masih dimuatkan dan ditulis semula dalam bentuk semasa pada simpanan seterusnya:
  - format 1.x dimigrasikan pada pemuatan pertama (yang asal disimpan sebagai `config.yaml.1x.bak`): blok `profile:` peringkat atas pra-0.11 menjadi `profiles: [{id: default}]`, dan `country` teks bebas menjadi kod ISO
  - `email.provider` tidak lagi dibaca; ia gugur pada simpanan seterusnya
  - `smtp.use_tls` boleh ditetapkan secara eksplisit
  - `options.english_copy` (senarai pilihan, tambahan): tiada atau kosong mengekalkan surat lama yang hanya bertulis teks tempatan
  - kunci yang telah dialih keluar seperti `pipeline.auto_confirm` diabaikan
- **Perintah dan bendera CLI** yang dipaparkan oleh `delistd --help` dan `delistd <command> --help`:
  - Nama, hujah dan maksud kekal sama.
  - Kod keluar: 0 bermaksud berjaya dan bukan sifar bermaksud gagal. Dua bendera menggunakannya dengan sengaja: `delistd update --check` keluar dengan 1 apabila kemas kini tersedia, dan `audit-brokers --fail-on-dead` keluar dengan bukan sifar apabila broker mati. `fill` dan `confirm` keluar dengan bukan sifar apabila setiap item dalam satu larian gagal, dan `delistd update` keluar dengan bukan sifar apabila ia menolak senarai yang lebih 20% entrinya menukar e-mel, `opt_out_url`, domain laman web atau id (`--force` menerapkannya).
  - Bendera yang ditandakan usang (deprecated) terus berfungsi, dengan amaran, sehingga versi major seterusnya. (`monitor --once` ditandakan usang dalam 1.x dan dialih keluar dalam 2.0; `auto --once` ialah bendera lain yang masih digunakan.)
- **`history.db`**: pangkalan data dimigrasikan secara automatik pada larian pertama selepas naik taraf, tanpa langkah manual. Lajur hanya ditambah; `broker_responses.reviewed`, `broker_responses.unverified` dan `removal_requests.minimal` (0 bagi baris sebelum ia wujud) ialah tambahan sedemikian. Menurunkan ke versi lebih lama selepas peningkatan tidak disokong.
- **Format `brokers.yaml`** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes`, serta `countries`, `language` dan `search_url` pilihan): `delistd update` pada mana-mana keluaran 3.x mengambil senarai semasa daripada `main`, jadi format hanya boleh menambah medan pilihan. `id` sepadan dengan `[A-Za-z0-9][A-Za-z0-9._-]*` (yang dihantar bersama berhuruf kecil); nama fail draf dan tangkapan skrin bagi id berhuruf besar ialah id berhuruf kecil ditambah cincangan pendek. Senarai `options.broker_file` anda sendiri kekal sah.
- Nama medan **`delistd export --format json`**: medan boleh ditambah, tidak pernah dinamakan semula atau dialih keluar. Alat yang memproses laporan bukti boleh bergantung padanya. 1.3 menambah `pipeline_set_by` dan respons serta nilai aliran kerja `no_data_held`; setiap permintaan membawa `minimal` (sama ada surat dihantar dengan `minimal_details`; false bagi baris lama); pengguna harus mengabaikan nilai yang tidak mereka kenali.

## Tidak dilindungi: boleh berubah dalam mana-mana keluaran

- UI web: halamannya, laluan, titik akhir HTMX dan reka letak. Ia antara muka setempat, bukan API.
- Output CLI yang boleh dibaca manusia: jadual, emoji dan perkataan. Gunakan `export --format json` untuk apa-apa yang dibaca mesin.
- Perkataan surat permintaan pemadaman dan aduan serta terjemahannya, dan teks terjemahan UI web. Ia ditambah baik apabila balasan broker mengajar kami apa yang berkesan.
- `delistd mcp` (pelayan MCP, nama dan hujah alatnya, dan subperintah `approve`/`pending`nya). Ia eksperimen dan di luar kontrak kestabilan sehingga ia dinaikkan taraf di sini.
- Kandungan senarai broker, `data/social.yaml` (senarai semak pemadaman akaun), `data/authorities.yaml` dan pratetap penyedia mel dalam persediaan. Pratetap hanya mengisi medan terlebih dahulu, jadi pratetap yang berubah tidak pernah mengubah konfigurasi yang disimpan.
- Perintah tersembunyi, seperti `guides`, penjana halaman laman web projek.
- Pakej Go di bawah `internal/`. Delistd ialah program, bukan perpustakaan.

## Akan dihentikan dalam Delistd 4.0

Perkara ini masih berfungsi dalam 3.x. Delistd mencetak nota tentang setiap satu, dan hanya apabila ia berkaitan dengan persediaan anda (halaman Tetapan turut menunjukkan yang pertama dan ketiga). Persediaan yang sudah terkini tidak akan melihat apa-apa.

- **`global` di sebelah wilayah lain** dalam `options.regions` atau `--region`, seperti `[eu, global]`. Pada masa ini `global` menjadikan senarai sepadan dengan setiap broker. Dalam 4.0 ia tidak lagi berbuat demikian, jadi `[eu, global]` berkelakuan seperti `[eu]`. `[global]` sahaja hanya memilih broker global. Buang `global` jika anda hanya maksudkan EU; broker global sudah disertakan untuk sebarang set wilayah, dan senarai kosong masih bermaksud semua orang.
- **Fail konfigurasi 1.x dan nama Eraser yang lama.** 4.0 tidak lagi menukar `config.yaml` 1.x (sebarang pemuatan 3.x sudah melakukannya dan menyimpan `config.yaml.1x.bak`), tidak lagi membaca kata laluan mel yang dimeterai di bawah kunci lama `eraser/config-secret/v1`, dan tidak lagi mengesan jadual OS yang dipasang di bawah nama Eraser. Pemuatan 3.x menyimpan semula kata laluan sedemikian di bawah kunci semasa dengan sendirinya; jika tidak boleh (konfigurasi baca sahaja atau dilindungi frasa laluan), masukkan semula kata laluan dalam Tetapan atau dengan `delistd init`. Gantikan jadual lama dengan `delistd schedule install`.
- **Direktori data `~/.eraser`.** 4.0 hanya mencari dalam `~/.delistd`. Jika nota menyatakan data anda berada di `~/.eraser`, jalankan `mv ~/.eraser ~/.delistd`.
- **Nama arahan lama.** `update-brokers` → `update`, `list-brokers` → `brokers list`, `add-broker` → `brokers add`, `mark-bounced` → `bounces mark`, `cleanup-bounces` → `bounces clear`, `status` → `pipeline` / `pipeline requests`. Nama lama melakukan perkara yang sama sehingga 4.0 membuangnya; tukarkannya dalam skrip anda. `audit-brokers` dan `validate-brokers` tidak dibuang: kedua-duanya cuma tidak lagi dipaparkan dalam `--help`.

## Penamaan semula Eraser → Delistd

Projek ini dinamakan semula daripada Eraser kepada Delistd dalam 2.3. Setiap nama lama terus berfungsi sepanjang 2.x. 3.0 mengalih keluar perintah `eraser`, pemboleh ubah persekitaran `ERASER_*` dan teg imej `ghcr.io/drumandbytes/eraser`; [upgrading-to-3.0.md](upgrading-to-3.0.md) menyenaraikan apa yang perlu diubah. Dua ubah hala kekal: `eraser.drumandbytes.dev` ke `delistd.dev` (laluan dikekalkan) dan cask Homebrew `eraser`, yang dinamakan semula oleh tap kepada `delistd`.

Laluan modul Go lama `github.com/drumandbytes/eraser/cmd/eraser@latest` tidak pernah berfungsi untuk 2.x (Go mengabaikan teg v2+ tanpa akhiran modul `/v2`) dan di bawah laluan lama ia secara senyap memasang v1.8.0. Gunakan `@main`, Homebrew, Docker atau muat turun keluaran. Tiada ubah hala untuk laluan modul Go.

Apa yang berubah nama dan cara persediaan sedia ada dibawa ke hadapan terdapat dalam [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
