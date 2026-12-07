<!-- description: Cara menangani balasan data broker atas permintaan penghapusan Anda: konfirmasi, pemeriksaan identitas, penolakan, dan apa yang diklasifikasikan Delistd secara otomatis. -->

# Menangani balasan broker

Apa yang harus dilakukan saat data broker menjawab permintaan penghapusan. Sebagian besar balasan tidak memerlukan
perubahan di repo; yang memerlukannya adalah fakta tingkat broker, yang dicatat di `data/brokers.yaml`.

## Bagaimana balasan sampai kepada Anda

Balasan masuk ke kotak surat tempat Anda mengirim. `delistd monitor` mengambil email
dari domain broker lewat IMAP, mengklasifikasikan masing-masing (`internal/inbox/classify.go`) dan menulis
baris riwayat dan alur; `delistd pipeline` menampilkan apa yang masih memerlukan manusia.
Membaca kotak masuk secara manual adalah pekerjaan yang sama tanpa penulisan ke basis data.

Status per permintaan (terkirim, diakui, terkonfirmasi, terlambat) berada di kotak surat Anda dan
riwayat SQLite; bukan di repo ini. Hanya fakta tentang *broker itu sendiri* yang masuk ke
`data/brokers.yaml`. Lihat [EU-NOTES.md](../EU-NOTES.md) untuk alasan mengapa tidak ada
berkas status tinjauan di sini.

Setelah Anda menindaklanjuti sebuah balasan, pindahkan dari kotak masuk (Sampah tidak masalah: itu
dapat dipulihkan, dan tidak ada yang di sini mengosongkan sampah).

## Balasan → tindakan

Klasifikasi sesuai dengan `ResponseType` di `internal/inbox/response.go`.

| Isi balasan | Jenis | Tindakan |
|---|---|---|
| Penghapusan selesai / disupresi / “kami tidak lagi menyimpan data Anda” | `success` | tidak ada: arsipkan email |
| “Tidak ada catatan / tidak ada kecocokan untuk Anda” dari broker yang asli | `no_data_held` (Tidak menyimpan data) | tidak ada: mereka tetap broker sungguhan, pengambilan data ulang di kemudian hari mungkin mencantumkan Anda lagi |
| “Kami bukan data broker” / “hanya B2B, di luar cakupan” | `rejected` | hapus entri dari `data/brokers.yaml`, lalu periksa batas bawah jumlah (di bawah) |
| “Kami tidak memproses ini lewat email - gunakan formulir / portal web kami” | `form_required` | atur `email: ""`, atur/segarkan `opt_out_url` ke formulir yang mereka sebutkan, tambahkan baris `notes:` bertanggal |
| “Kami hanya menyimpan data untuk negara X; berhenti mengirimi kami permintaan dari tempat lain” | - | atur `countries: [XX]` (kode ISO) dan tambahkan baris `notes:` bertanggal; hapus entrinya jika mereka meminta penghapusan |
| Tidak mau bertindak tanpa dokumen identitas pemerintah | - | atur `category: requires-id`, tambahkan baris `notes:` bertanggal (pengguna mengecualikan kategori ini secara massal) |
| Tautan konfirmasi / identitas untuk diklik | `confirmation_required` | klik (atau jalankan `delistd confirm`): tidak ada perubahan data |
| Terpental / alamat mati | `bounced` | `delistd mark-bounced <id>`, atau atur `email: ""` + catatan bertanggal secara manual. Jangan pernah menghapus broker sungguhan karena email terpental: `MarkEmailUnreachable` di `internal/broker/broker.go` ada agar catatannya tetap tersimpan untuk alamat yang berfungsi di kemudian hari |
| Menolak berdasarkan pengecualian undang-undang yang sah (FCRA / GLBA / DPPA), jalan buntu sungguhan | `rejected` | atur `email: ""`, tambahkan baris `notes:` bertanggal yang menyebut dasarnya; pertahankan barisnya (lihat entri `goodhire`) |

Balasan `no_data_held` tidak memerlukan tindakan, tetapi periksa dulu: permintaan berpindah ke “Tidak menyimpan data” hanya jika balasannya meyakinkan (sedikitnya 0,7) dan tidak ditandai untuk ditinjau. Baris subjek seperti “not found” atau “no record” tidak dihitung sebagai penolakan dengan sendirinya; isi pesan yang menentukan. Gunakan tindakan reklasifikasi (`monitor --reclassify`) pada balasan lama yang masih tampil sebagai `rejected` dan terbaca sebagai tanpa catatan. Balasan bersyarat dan permintaan verifikasi identitas tetap perlu ditinjau.

Reklasifikasi bekerja dari teks yang tersimpan, tanpa mengambil email. Ia menyelesaikan permintaan saat ini dan pekerjaan tertunda yang digantikan hanya jika balasan terbaru meyakinkan, dan mempertahankan permintaan serta tugas yang lebih baru, pekerjaan yang selesai atau dilewati, progres alur manual, pesan asli, dan catatan tugas.

“Hapus entri” vs. “kosongkan email” adalah soal penilaian: hapus jika
perusahaan itu benar-benar bukan broker dan tidak ada yang bisa dihubungi kembali; kosongkan + beri
catatan jika mereka broker yang hanya tidak bisa dijangkau lewat email, atau jalan buntu yang layak
diingat.

## Mengedit `data/brokers.yaml`

- **Catatan bertanggal**: `notes: '<ringkasan> (YYYY-MM-DD): <detail, kutip balasan jika berguna>'`. Tambahkan ke catatan yang ada alih-alih mengganti riwayatnya.
- **Commit**: sebisa mungkin satu perubahan entri per commit, dengan scope `fix(brokers):` atau `chore(brokers):`. Conventional Commits; release-please membacanya.
- **Berkas yang dihasilkan**: `site/data/brokers.json` dan `site/data/guides.json` dihasilkan oleh `delistd guides` dan diabaikan git; Hugo membangun halaman panduan dari berkas-berkas itu (`site/content/brokers/_content.gotmpl`). Jangan hasilkan ulang untuk perubahan data.
- **Batas bawah jumlah**: setelah menambah/menghapus apa pun, jalankan `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, dan `EU-NOTES.md` semuanya menyatakan “1,000+”: jaga jumlah sebenarnya tetap di atas atau sama dengan 1.000 atau perbaiki dokumen-dokumen itu. CI `internal/broker` juga gagal di bawah `MinSaneBrokerCount` (200).
