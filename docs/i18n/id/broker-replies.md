<!-- description: Cara menangani balasan broker data atas permintaan penghapusan Anda: konfirmasi, pemeriksaan identitas, penolakan, dan apa yang diklasifikasikan Delistd secara otomatis. -->

# Menangani balasan broker

Apa yang harus dilakukan saat broker data menjawab permintaan penghapusan. Sebagian besar balasan tidak memerlukan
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

**Pengirim tidak terverifikasi.** Header `From` dapat dipalsukan, jadi balasan yang terbaca sebagai berhasil atau “Tidak menyimpan data” hanya dipercaya bila server penerima menjamin pengirimnya (`dmarc=pass`, atau `dkim=pass` untuk domain pengirim) atau balasan itu mengutip `Message-ID` dari email yang dikirim Delistd ke broker tersebut. Jika tidak, balasan ditahan: disimpan dengan tanda “Perlu ditinjau” dan tingkat keyakinan dibatasi 0,5, tanpa mengubah status permintaan; halaman Alur menampilkannya agar Anda baca. Header `Authentication-Results` hanya dipercaya bila authserv-id-nya cocok dengan domain host kotak masuk, penyedia yang dikenal, atau `inbox.auth_server_id`, dan DKIM harus ditandatangani oleh domain pengirim (`header.d`; `header.i` hanya sebagai cadangan; penyelarasan relaxed). Email tanpa header tepercaya dihitung tidak terverifikasi, bukan dipalsukan. “Tandai Sudah Ditinjau” menghapus tanda dan, untuk balasan berhasil atau tanpa data, menerapkan statusnya; balasan yang sudah ditinjau tidak ditandai lagi oleh pemindaian ulang atau `monitor --reclassify`. Pemberitahuan email terpental menjalani pemeriksaan yang sama, dan email terpental yang mengutip `Message-ID` yang dikirim Delistd juga dianggap terverifikasi; email terpental lain untuk alamat broker sungguhan dilaporkan sebagai tidak terverifikasi dan hanya dibersihkan dengan `bounces clear --include-unverified`. Halaman balasan dan `delistd pipeline replies` menunjukkan mengapa pengirimnya tidak terverifikasi.

**Menetapkan sendiri jenis balasan.** Bila pengklasifikasi tidak dapat menentukan arti sebuah balasan ("We do not hold any personal data about you", "The data related to the details you provided has been deleted"), bukalah dari Perlu ditinjau dan gunakan “Tentukan jenis sendiri” di halaman tinjauan: Selesai, Tidak menyimpan data, Formulir diperlukan, Konfirmasi diperlukan, atau Ditolak. Jenis disimpan dengan keyakinan penuh, tanda dihapus, pemindaian ulang atau `delistd monitor --reclassify` membiarkannya, dan permintaan terbaru broker berpindah ke tahap yang sesuai, sama seperti bila balasan itu datang dengan klasifikasi tersebut (balasan yang lebih lama daripada pengiriman terbaru tidak mengubah tahap). CLI melakukan hal yang sama dengan `delistd pipeline replies --needs-review` untuk mendaftarkannya dan `delistd pipeline review <id> [--type t]` untuk menyelesaikan satu.

**Surat tindak lanjut.** Dengan `options.followup` aktif, broker yang sama sekali tidak membalas setelah tenggat menerima surat tindak lanjut (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`) pada pengiriman berikutnya; surat itu muncul di riwayat dan laporan bukti dengan nama templat tersebut. Balasan apa pun, termasuk email terpental atau yang belum terklasifikasi, membuat pengiriman berikutnya kembali menjadi permintaan biasa, jadi klasifikasikan balasan sebelum siklus berikutnya. Broker yang masih diam setelah tindak lanjutnya tidak ditanya lagi sampai `resend_after_days`; susun pengaduan dengan `delistd complaint` sebagai gantinya.

**Surat minimal.** Dengan `options.minimal_details` aktif, surat hanya memuat nama, email, dan negara, jadi bersiaplah menerima lebih banyak balasan "we need more information to find you". Jawab itu secara manual dengan detail tambahan yang diminta broker; itu kompromi yang disengaja, bukan kesalahan broker.

**Balasan dari domain lain.** Balasan dicocokkan dengan broker lewat domain pengirimnya terlebih dahulu, lalu lewat subdomainnya (`mg.mailer.intelius.com` untuk `intelius.com`). Induk terindeks yang terdekat menang, dan platform bersama seperti `hubspot.com` tidak memiliki subdomain.

Platform privasi atau helpdesk (OneTrust, Zendesk, Jira) yang menjawab dari domainnya sendiri dicocokkan lewat `Message-ID` yang dikutipnya di `In-Reply-To` atau `References`: broker adalah yang permintaannya membawa id itu. Id yang dikutip adalah cara balasan ditemukan, jadi balasan berhasil atau “Tidak menyimpan data” dari pengirim semacam itu tetap memerlukan hasil `dmarc` atau `dkim` yang lolos, atau ditahan untuk ditinjau.

Bila tidak ada yang cocok, `delistd monitor --unmatched` mendaftar email terbaru yang tampak seperti balasan (domain platform privasi atau subjek bernuansa privasi), dan `delistd monitor --attach <message-id> --broker <id>` memasukkan satu ke broker yang Anda sebut. Di halaman Alur, padanannya adalah Balasan Tak Cocok, lalu Arsipkan di bawah broker ini. Anda yang membacanya, jadi dianggap terjamin, dan `Message-ID`-nya sendiri disimpan agar balasan berikutnya dari platform dalam utas itu cocok dengan sendirinya. Tidak ada yang disimpan sampai Anda melampirkannya.

Masih tidak cocok: balasan dari domain lain yang tidak mengutip apa pun dari kami (banyak sistem tiket mengirim tanda terima pertamanya sebagai utas baru), dan balasan untuk permintaan tanpa `Message-ID` tersimpan, seperti yang ditandai terkirim secara manual.

**Profil mana yang menerima balasan.** Bila beberapa profil berbagi kotak surat, balasan dicatat pada profil yang emailnya membawa `Message-ID` yang dikutip (`In-Reply-To` atau `References`). Balasan yang tidak mengutip apa pun masuk ke profil yang paling baru mengirim email ke broker itu.

**Batas koneksi.** `monitor` memberi setiap kotak masuk 30 detik untuk terhubung, 60 detik per perintah IMAP, dan 5 menit secara keseluruhan, sehingga server yang macet tidak dapat menghentikan pemindaian.

Setelah Anda menindaklanjuti sebuah balasan, pindahkan dari kotak masuk (Sampah tidak masalah: itu
dapat dipulihkan, dan tidak ada yang di sini mengosongkan sampah).

## Balasan → tindakan

Klasifikasi sesuai dengan `ResponseType` di `internal/inbox/response.go`.

| Isi balasan | Jenis | Tindakan |
|---|---|---|
| Penghapusan selesai / dimasukkan ke daftar supresi / “kami tidak lagi menyimpan data Anda” | `success` | tidak ada: arsipkan email |
| “Tidak ada catatan / tidak ada kecocokan untuk Anda” dari broker yang asli | `no_data_held` (Tidak menyimpan data) | tidak ada: mereka tetap broker sungguhan, pengambilan data ulang di kemudian hari mungkin mencantumkan Anda lagi |
| “Kami bukan broker data” / “hanya B2B, di luar cakupan” | `rejected` | periksa kebijakan privasinya. Jika tidak menyimpan data orang selain pelanggannya sendiri: hapus entri dari `data/brokers.yaml`, lalu periksa batas bawah jumlah (di bawah). Jika hanya menyimpan orang dalam peran pekerjaannya: setel `b2b: true` dan tambahkan catatan bertanggal. Jika perusahaan B2B meminta dikeluarkan dari daftar: hapus dan catat di [broker-leads.md](broker-leads.md#removed-at-the-companys-request) |
| “Kami tidak memproses ini lewat email - gunakan formulir / portal web kami” | `form_required` | atur `email: ""`, atur/segarkan `opt_out_url` ke formulir yang mereka sebutkan, tambahkan baris `notes:` bertanggal |
| “Kami hanya menyimpan data untuk negara X; berhenti mengirimi kami permintaan dari tempat lain” | - | atur `countries: [XX]` (kode ISO) dan tambahkan baris `notes:` bertanggal; hapus entrinya jika mereka meminta penghapusan |
| Tidak mau bertindak tanpa dokumen identitas pemerintah | - | tolak dahulu dengan `delistd pipeline refuse-id <id> --send` (permintaan GDPR dan UK GDPR). Jika mereka tetap bersikeras: atur `category: requires-id`, tambahkan baris `notes:` bertanggal (pengguna mengecualikan kategori ini secara massal) |
| Tautan konfirmasi / identitas untuk diklik | `confirmation_required` | klik (atau jalankan `delistd confirm`): tidak ada perubahan data. `confirm` hanya membuka tautan `https` di domain milik broker itu sendiri |
| Menyebut "We hold only mobile advertising IDs; send your MAID / IDFA / AAID" | apa saja (tanda, bukan jenis) | Ditandai “Meminta ID iklan”. Jawab dengan `delistd pipeline reply-adid <id> [--label phone] --send` atau kotak “Balas dengan ID iklan” di halaman tinjauan. ID berasal dari `advertising_ids` profil dan dikirim sekali, ke alamat milik broker itu sendiri. Jangan pernah memasukkannya ke templat permintaan atau `notes:`. Balasan yang tersimpan sebelumnya mendapat tanda setelah `delistd monitor --reclassify` |
| Terpental / alamat mati | `bounced` | `delistd bounces mark <id>`, atau atur `email: ""` + catatan bertanggal secara manual. Jangan pernah menghapus broker sungguhan karena email terpental: `MarkEmailUnreachable` di `internal/broker/broker.go` ada agar catatannya tetap tersimpan untuk alamat yang berfungsi di kemudian hari |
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
- **Batas bawah jumlah**: setelah menambah/menghapus apa pun, jalankan `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, situs web, dan halaman penyiapan web semuanya menyatakan “1,400+”: jaga jumlah sebenarnya tetap di atas atau sama dengan 1.400 atau perbaiki semuanya ([auditing.md](auditing.md#the-public-count-claim)). CI `internal/broker` juga gagal di bawah `MinSaneBrokerCount` (200).
