---
title: "Apabila broker mengabaikan anda"
description: "Apabila broker data mengabaikan permintaan anda: tarikh akhir, bukti yang perlu disimpan, dan cara membuat aduan kepada pihak berkuasa penyeliaan, serta apa yang boleh dijangka."
---

Kebanyakan broker mematuhi sebaik sahaja permintaan tiba: permintaan itu sendiri, dan liabiliti yang diwujudkannya, sudah memadai. Ada yang tidak, dan inilah langkah-langkah seterusnya.

## 1. Ketahui tarikh akhir

- GDPR (EU/EEA): satu bulan dari hari pengawal menerima permintaan.
  Boleh dilanjutkan sehingga dua bulan lagi hanya jika mereka memberitahu anda, dengan sebab,
  dalam tempoh bulan pertama.
- UK GDPR: sama, satu bulan, boleh dilanjutkan dua bulan.
- CCPA (California): 45 hari, boleh dilanjutkan sekali sehingga jumlah 90 hari dengan notis.
- Undang-undang negeri AS yang lain: biasanya 45 hari (ada yang 30), selalunya dengan satu lanjutan.

"Kami telah menerima e-mel anda" yang automatik bukan respons. Tarikh akhir terlepas apabila
tempoh berlalu tanpa jawapan yang substantif, tanpa pengesahan pemadaman dan tanpa
penolakan yang berasas.

## 2. Simpan bukti

Jalankan `delistd export`. Ia menghasilkan satu dokumen bagi setiap broker: apa yang dihantar
dan bila, salinan permintaan, setiap balasan dan tarikhnya, peringkat aliran kerja
semasa, dan senarai jelas pengawal yang **melepasi tarikh akhir tanpa
respons yang substantif**. Tarikh akhir dikira daripada penghantaran pertama selepas balasan substantif terakhir broker; penghantaran semula automatik tidak memulakannya semula. `--format html` dicetak dengan kemas ke PDF untuk dilampirkan
pada aduan.

Aduan lebih kukuh jika anda boleh menunjukkan:

- permintaan asal (tarikh, penerima, teks penuh);
- bukti ia telah dihantar (bukan lantunan balik, atau balasan yang memetiknya);
- sebarang akuan penerimaan atau balasan separa, dengan tarikh;
- tarikh tempoh itu tamat;
- bagi penolakan: sebab yang mereka nyatakan, supaya anda boleh menjelaskan mengapa ia tidak berasas.

`delistd export` menghimpunkan semua ini kecuali resit penghantaran mentah daripada penyedia
mel anda; simpan juga yang itu.

## 3. Pilih pihak berkuasa penyeliaan yang betul

Di bawah GDPR Perkara 77, anda boleh membuat aduan kepada pihak berkuasa
perlindungan data di negara EU/EEA tempat anda tinggal, tempat anda bekerja, atau tempat
pelanggaran berlaku, pilihan anda. [Halaman pihak berkuasa](/ms/authorities/)
menyenaraikan kesemuanya; `delistd export` juga menamakan yang bagi negara anda.

- Broker rentas sempadan: anda tetap membuat aduan kepada pihak berkuasa *tempatan* anda. Bagi
  syarikat yang beroperasi di beberapa negara EU, pihak berkuasa itu bekerjasama dengan
  pihak berkuasa "peneraju" broker di bawah mekanisme pusat sehenti; anda tidak perlu
  memastikan yang mana satu atau membuat aduan di luar negara.
- Jerman: bagi aduan terhadap syarikat swasta, hubungi pihak berkuasa penyeliaan
  negeri persekutuan anda sendiri (Land), bukan BfDI persekutuan. Laman BfDI
  memaut senarai 16 pihak berkuasa negeri.
- UK: buat aduan kepada ICO di
  [ico.org.uk/make-a-complaint](https://ico.org.uk/make-a-complaint/).

## 4. Failkan aduan

Setiap pihak berkuasa menerima aduan secara percuma, kebanyakannya melalui borang dalam talian. Sertakan:

- pengenalan dan butiran hubungan anda;
- nama broker dan (jika diketahui) alamatnya;
- apa yang anda minta dan bila, dan bahawa anda bergantung pada Perkara 17;
- apa yang mereka lakukan atau tidak lakukan, dengan tarikh;
- PDF `delistd export` dan rekod mel anda sebagai lampiran;
- apa yang anda mahu: perintah supaya mereka memadam data anda dan mengesahkannya.

Anda tidak memerlukan peguam, dan anda tidak perlu telah mengalami kemudaratan tertentu.

## 5. Apa yang boleh dijangka

- Pihak berkuasa mesti memaklumkan anda tentang perkembangan dalam tempoh tiga bulan, dan anda boleh
  mencabarnya di mahkamah (Perkara 78) jika ia berdiam diri atau menolak kes
  tanpa sebab yang baik.
- Hasilnya berbeza-beza: daripada surat kepada broker (selalunya mencukupi dengan sendirinya), perintah
  mengikat untuk memadam, hingga denda.
- Kebanyakan pihak berkuasa lambat; kes boleh mengambil masa satu hingga beberapa tahun. Tetapi
  aduan yang terbuka itu sendiri ialah tekanan kepada syarikat, dan banyak broker menyelesaikan
  permintaan individu itu sebaik sahaja pihak berkuasa menghubungi mereka.

## 6. Pampasan

GDPR Perkara 82 memberi hak kepada pampasan bagi kerosakan material *atau* bukan material
(termasuk tekanan emosi) yang disebabkan oleh pelanggaran. Tuntutan melalui mahkamah sivil
biasa di negara anda, selalunya melalui laluan tuntutan kecil. Jumlah yang
diawardkan bagi satu permintaan pemadaman yang diabaikan adalah sederhana, tetapi pilihan itu wujud.

## 7. noyb dan laluan kolektif

[noyb.eu](https://noyb.eu) menerbitkan templat aduan sedia guna, dan
kadangkala mengambil kes strategik secara langsung. Sesetengah negara juga membenarkan organisasi
pengguna atau privasi membawa tindakan perwakilan di bawah Perkara 80.

## 8. Amerika Syarikat

- California: laporkan perniagaan yang tidak bertindak balas kepada California Privacy
  Protection Agency (CPPA) atau Peguam Negara negeri.
- Negeri lain: aduan dihantar ke pejabat Peguam Negara negeri; secara amnya
  tiada hak tindakan persendirian bagi kegagalan pemadaman.
- California DELETE Act: penduduk boleh menghantar satu permintaan pemadaman kepada setiap
  broker data berdaftar melalui platform DROP negeri
  ([privacy.ca.gov/drop](https://privacy.ca.gov/drop/)). Broker perlu
  memproses permintaan sejak 1 Ogos 2026 dan mempunyai 90 hari untuk memadam selepas
  pemadanan. Gunakannya dahulu, kemudian kejar broker individu yang mengabaikan anda.

---

*Tiada satu pun daripada ini ialah nasihat undang-undang. Anda bertanggungjawab atas apa yang anda serahkan kepada mana-mana
pihak berkuasa.*
